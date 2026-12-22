package provider

import (
	"strings"
	"testing"
)

// A password is most likely to break the URL it sits in: '#', '%', '/', '?'
// and a space all end or spoil the part of the address it belongs to. An
// address that cannot be read is where the check matters most.
func TestABaseURLWithAPasswordIsRefusedHoweverItIsWritten(t *testing.T) {
	t.Parallel()
	for _, endpoint := range []string{
		"https://user:hunter2@host.invalid/v1",
		"//user:hunter2@host.invalid/v1",
		"https://user:hunt#er2@host.invalid/v1",
		"https://user:hunt%er2@host.invalid/v1",
		"https://user:hunt/er2@host.invalid/v1",
		"https://user:hunt?er2@host.invalid/v1",
		"https://user:hunt er2@host.invalid/v1",
		"https://user:hunt[er2@host.invalid/v1",
		// Without a scheme the address is read as a path or as something else.
		"user:hunter2@host.invalid/v1",
		"hunter2@host.invalid/v1",
	} {
		err := RefuseCredentialedEndpoint(endpoint)
		if err == nil {
			t.Errorf("%s was accepted", endpoint)
			continue
		}
		if strings.Contains(err.Error(), "hunt") || strings.Contains(err.Error(), "er2") {
			t.Errorf("the refusal of %s repeats the password: %v", endpoint, err)
		}
		if !strings.Contains(err.Error(), "/key") {
			t.Errorf("the refusal of %s does not say where a key belongs: %v", endpoint, err)
		}
	}
}

func TestABaseURLWithoutAPasswordIsNotRefused(t *testing.T) {
	t.Parallel()
	for _, endpoint := range []string{
		"", DefaultBaseURL, "http://localhost:11434/v1", "localhost:11434/v1", "host.invalid", "https://[::1]:8080/v1",
		// An @ after the host is part of the address, not a login.
		"https://gateway.invalid/v1/@cf/meta", "https://gateway.invalid/v1?owner=a@b",
		// Broken, and someone else's to report.
		"https://host.invalid:port/v1",
	} {
		if err := RefuseCredentialedEndpoint(endpoint); err != nil {
			t.Errorf("%q was refused: %v", endpoint, err)
		}
	}
}

// An address saved by a version that did not check is still on disk, and has to
// be named somehow. What is shown never holds a part of the password, and still
// says which host it is when that can be told.
func TestAnAddressIsShownWithoutItsPassword(t *testing.T) {
	t.Parallel()
	for endpoint, want := range map[string]string{
		"https://user:hunter2@host.invalid/v1":     "https://…@host.invalid/v1",
		"https://hunter2@host.invalid:8443/v1?a=b": "https://…@host.invalid:8443/v1?a=b",
		"//user:hunter2@host.invalid/v1":           "//…@host.invalid/v1",
		"https://us%40er:hunt%2Fer2@host.invalid":  "https://…@host.invalid",
		// Broken by the password, or with an @ too many: what looks like the
		// host may be the middle of it.
		"https://user:hunt#er2@host.invalid/v1": "(hidden)",
		"https://user:hunt%er2@host.invalid/v1": "(hidden)",
		"https://hunt@er2/x@host.invalid/v1":    "(hidden)",
		"https://hunt@er2?x@host.invalid/v1":    "(hidden)",
		"https://hunt@er2#x@host.invalid/v1":    "(hidden)",
		"user:hunter2@host.invalid/v1":          "(hidden)",
		// Nothing to hide.
		"":                                    "",
		DefaultBaseURL:                        DefaultBaseURL,
		"https://gateway.invalid/v1/@cf/meta": "https://gateway.invalid/v1/@cf/meta",
		"https://host.invalid:port/v1":        "https://host.invalid:port/v1",
	} {
		if got := ShownEndpoint(endpoint); got != want {
			t.Errorf("%s is shown as %q, want %q", endpoint, got, want)
		}
	}
	for _, endpoint := range []string{"https://hunt@er2/x@host.invalid/v1", "https://hunt@er2?x@host.invalid/v1"} {
		if err := RefuseCredentialedEndpoint(endpoint); err == nil || strings.Contains(err.Error(), "er2") {
			t.Errorf("the refusal of %s names part of the password: %v", endpoint, err)
		}
	}
}
