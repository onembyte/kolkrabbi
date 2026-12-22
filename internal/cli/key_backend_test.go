package cli

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/onembyte/kolkrabbi/internal/keystore"
	"github.com/onembyte/kolkrabbi/internal/provider"
	"github.com/onembyte/kolkrabbi/internal/secret"
)

// playSecurity plays /usr/bin/security for the CLI: a login keychain, items
// by account, the -w read, the delete with its stderr sentence and exit 0.
type playSecurity struct {
	items map[string]string
	calls int
}

func (p *playSecurity) LookPath(name string) (string, error) { return "/usr/bin/" + name, nil }
func (p *playSecurity) Run(_ context.Context, argv []string, stdin string) ([]byte, int, error) {
	p.calls++
	if p.items == nil {
		p.items = map[string]string{}
	}
	account := func(f []string) string {
		for i, a := range f {
			if a == "-a" && i+1 < len(f) {
				return strings.Trim(f[i+1], `"`)
			}
		}
		return ""
	}
	if len(argv) > 1 && argv[1] == "-q" {
		f := strings.Fields(stdin)
		for i, a := range f {
			if a == "-w" && i+1 < len(f) {
				p.items[account(f)] = strings.Trim(f[i+1], `"`)
			}
		}
		return nil, 0, nil
	}
	switch argv[1] {
	case "login-keychain":
		return []byte("\"/Users/x/Library/Keychains/login.keychain-db\"\n"), 0, nil
	case "find-generic-password":
		v, ok := p.items[account(argv)]
		if !ok {
			return nil, 44, nil
		}
		for _, a := range argv {
			if a == "-w" {
				return []byte(v + "\n"), 0, nil
			}
		}
		return []byte("class: genp\n"), 0, nil
	case "delete-generic-password":
		if _, ok := p.items[account(argv)]; !ok {
			return nil, 44, nil
		}
		delete(p.items, account(argv))
		return nil, 0, nil
	}
	return nil, 1, nil
}

// V05.S.b: `kolk key --backend keychain` moves a stored key into the
// keychain — read, write, read back, route, delete — says once what the
// keychain buys and nothing more, and the chain then resolves the key from
// the keychain; `--backend file` brings it back and the keychain item goes.
func TestKeyBackendMovesACredentialBothWays(t *testing.T) {
	t.Parallel()
	d := isolateHome(t)
	key := "sk-or-v1-" + strings.Repeat("m", 24)
	if err := keystore.NewFileStore(d.CredentialsFile()).Set(context.Background(), keystore.Ref{Provider: "openrouter"}, secret.New(key)); err != nil {
		t.Fatal(err)
	}
	play := &playSecurity{}
	a, out, errOut := newTestApp(t, "")
	a.keychainSpawner = play
	if code := runRetiredVerb(t, a, "key", "--backend", "keychain"); code != ExitOK {
		t.Fatalf("--backend keychain exit = %d: %s %s", code, out.String(), errOut.String())
	}
	if !strings.Contains(out.String(), "moved to the keychain") || !strings.Contains(errOut.String(), "encrypts the credential at rest") || !strings.Contains(errOut.String(), "nothing against code running as you") {
		t.Fatalf("move: out %q err %q", out.String(), errOut.String())
	}
	entry, err := keystore.NewFileStore(d.CredentialsFile()).Probe(context.Background(), keystore.Ref{Provider: "openrouter"})
	if err != nil || entry.Backend != keystore.BackendKeychain {
		t.Fatalf("manifest after move = %+v, %v; want the keychain route", entry, err)
	}
	if v, ok := play.items["openrouter/default"]; !ok || !strings.HasPrefix(v, "kolk-b64:") {
		t.Fatalf("keychain holds %q, want the tagged base64", v)
	}
	if strings.Contains(string(mustRead(t, d.CredentialsFile())), "kolk-b64:") {
		t.Fatal("the file still holds a value for a keychain-routed row")
	}
	res, err := keystore.Resolve(context.Background(), keystore.Ref{Provider: "openrouter"}, func(string) string { return "" }, routedStore(d.CredentialsFile(), play))
	if err != nil || res.Value.Reveal() != key || res.Source != "store (keychain)" {
		t.Fatalf("resolve from the keychain = %+v, %v", res, err)
	}

	out.Reset()
	errOut.Reset()
	if code := runRetiredVerb(t, a, "key", "--backend", "file"); code != ExitOK {
		t.Fatalf("--backend file exit = %d: %s %s", code, out.String(), errOut.String())
	}
	entry, _ = keystore.NewFileStore(d.CredentialsFile()).Probe(context.Background(), keystore.Ref{Provider: "openrouter"})
	if entry.Backend != keystore.BackendFile {
		t.Fatalf("manifest after moving back = %+v", entry)
	}
	if _, ok := play.items["openrouter/default"]; ok {
		t.Fatal("the keychain item outlived the move back: an orphan")
	}
	back, err := keystore.NewFileStore(d.CredentialsFile()).Get(context.Background(), keystore.Ref{Provider: "openrouter"})
	if err != nil || back.Reveal() != key {
		t.Fatalf("file after moving back = %v, %v", back, err)
	}
	if strings.Contains(errOut.String(), "encrypts the credential") {
		t.Fatal("the keychain notice was said for a move to the file")
	}
}

func mustRead(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// A key can be routed to a store this machine does not have, such as a keychain
// when the settings came from another machine. kolk then does not start. What it
// said to do was a command it no longer had, for something that needs that store.
// So the advice is followed here, to the letter, until kolk starts.
func TestTheAdviceForAKeyThatCannotBeReadWorks(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	d := isolateHome(t)
	seedFirstRunCatalog(t, d) // so that nothing is fetched
	openRouterEndpointShape(t)
	ref := keystore.Ref{Provider: "openrouter", Profile: "default"}
	if err := keystore.NewFileStore(d.CredentialsFile()).SetRouted(ctx, ref, "vault", "sk-or-v1-…gate", "hash", "", keystore.WriteMetadata{}); err != nil {
		t.Fatal(err)
	}
	start := func(stdin string) (*app, error) {
		a, _, _ := newTestApp(t, stdin)
		a.verifyOpenRouter = func(context.Context, secret.Secret) (provider.KeyStatus, error) { return provider.KeyStatus{}, nil }
		_, err := a.newAgent(ctx, &options{})
		return a, err
	}
	_, err := start("")
	if err == nil {
		t.Fatal("kolk started without the key it was told it has")
	}
	for _, step := range []string{"OPENROUTER_API_KEY", "`/key openrouter`"} {
		if !strings.Contains(err.Error(), step) {
			t.Errorf("the refusal does not give the step %s: %v", step, err)
		}
	}
	if strings.Contains(err.Error(), "--backend") {
		t.Errorf("moving a key needs the store that does not answer: %v", err)
	}

	key := "sk-or-v1-" + strings.Repeat("n", 24)
	setEnv(t, "OPENROUTER_API_KEY", key)
	a, err := start(key + "\n")
	if err != nil {
		t.Fatalf("kolk does not start with the variable set: %v", err)
	}
	if err := a.runKey(ctx, nil, []string{"openrouter"}); err != nil {
		t.Fatalf("/key openrouter: %v", err)
	}
	setEnv(t, "OPENROUTER_API_KEY", "")
	if _, err := start(""); err != nil {
		t.Errorf("kolk still does not start: %v", err)
	}
}

// Leaving the keychain can fail at the very end, with the key already moved. The
// copy left behind is named, with where to find it.
func TestACopyLeftInTheKeychainIsNamed(t *testing.T) {
	t.Parallel()
	d := isolateHome(t)
	if err := keystore.NewFileStore(d.CredentialsFile()).Set(context.Background(), keystore.Ref{Provider: "google"}, secret.New("AIzaSyACopyLeftInTheKeychainIsNamed")); err != nil {
		t.Fatal(err)
	}
	a, _, errOut := newTestApp(t, "")
	play := &playSecurity{}
	a.keychainSpawner = play
	if err := a.runKey(context.Background(), nil, []string{"--backend", "keychain", "google"}); err != nil {
		t.Fatal(err)
	}
	errOut.Reset()
	a.keychainSpawner = keepingKeychain{play}
	if err := a.runKey(context.Background(), nil, []string{"--backend", "file", "google"}); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"still in the keychain", "Keychain Access", "item named kolk with the account google/default"} {
		if !strings.Contains(errOut.String(), want) {
			t.Errorf("the warning does not say %q: %s", want, errOut)
		}
	}
}

// Wherever the trouble is met, the advice is about that provider's key.
func TestTheAdviceIsAboutTheKeyThatWasAskedFor(t *testing.T) {
	t.Parallel()
	d := isolateHome(t)
	if err := keystore.NewFileStore(d.CredentialsFile()).Set(context.Background(), keystore.Ref{Provider: "google"}, secret.New("AIzaSyTheAdviceIsAboutThisKeyOnly00")); err != nil {
		t.Fatal(err)
	}
	a, out, _ := newTestApp(t, "")
	play := &playSecurity{}
	a.keychainSpawner = play
	if err := a.runKey(context.Background(), nil, []string{"--backend", "keychain", "google"}); err != nil {
		t.Fatal(err)
	}
	a.keychainSpawner = silentKeychain{play}
	if err := a.runKey(context.Background(), nil, []string{"--backend", "file", "google"}); err == nil || !strings.Contains(err.Error(), "`/key google`") {
		t.Errorf("moving it: err = %v, want advice about the google key", err)
	}
	out.Reset()
	if err := a.runKey(context.Background(), nil, []string{"--why", "google"}); err != nil || !strings.Contains(out.String(), "`/key google`") {
		t.Errorf("/key --why gives no advice about the google key: %v\n%s", err, out)
	}
}

// keepingKeychain does everything but delete.
type keepingKeychain struct{ *playSecurity }

func (k keepingKeychain) Run(ctx context.Context, argv []string, stdin string) ([]byte, int, error) {
	if argv[1] == "delete-generic-password" {
		return nil, 36, nil
	}
	return k.playSecurity.Run(ctx, argv, stdin)
}
