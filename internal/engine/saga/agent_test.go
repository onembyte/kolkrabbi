package saga

import (
	"io"
	"strings"
	"testing"

	"github.com/onembyte/kolkrabbi/internal/engine"
	"github.com/onembyte/kolkrabbi/internal/enginetest"
	"github.com/onembyte/kolkrabbi/internal/provider"
)

func newTestAgent(srv *enginetest.Server) *engine.Agent {
	return engine.New(engine.Options{
		Client: provider.NewCompatibleClient(srv.URL), Model: "mock/model", Mode: engine.ModeCode, Permission: engine.PermissionFullAuto,
		Sess: enginetest.NewFakeSession("s_test", "mock/model"), Out: io.Discard,
	})
}

// The posture is said once, in the system message, where compaction cannot
// lose it. A chapter prompt that repeated it would pay for it every chapter.
func TestAChapterPromptDoesNotRepeatThePosture(t *testing.T) {
	t.Parallel()
	systemMessage := func(posture engine.Posture) string {
		sess := enginetest.NewFakeSession("s_1", "mock/model")
		engine.New(engine.Options{Mode: engine.ModeCode, Posture: posture, Sess: sess})
		return sess.GetMessages()[0].Content
	}
	ordinary := systemMessage("")
	directive, extended := strings.CutPrefix(systemMessage(engine.PostureSaga), ordinary)
	directive = strings.TrimSpace(directive)
	if !extended || directive == "" {
		t.Fatalf("the saga posture does not add to the ordinary system message: %q", directive)
	}
	chapter := chapterPrompt(Chapter{Number: 1, Title: "inspect the repository"}, "improve the project", "")
	if strings.Contains(chapter, directive) {
		t.Fatal("SAGA directive was copied into the durable user/chapter prompt")
	}
}
