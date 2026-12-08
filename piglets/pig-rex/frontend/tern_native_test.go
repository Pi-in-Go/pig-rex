package frontend

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	fe "github.com/MichaelKinsy/PiG/extensions/sdk/frontend"
	"github.com/MichaelKinsy/pigpen/piglets/pig-tern/frontend/terntest"
)

func mustMarshalRex(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return string(b)
}

func TestOpenDeclinesOutsideTern(t *testing.T) {
	sess, err := Frontend().Open(fe.Env{
		Getenv: func(k string) string {
			if k == "TERM_PROGRAM" {
				return "xterm-256color"
			}
			return ""
		},
	})
	if err != nil {
		t.Fatalf("Open returned error: %v", err)
	}
	if sess != nil {
		t.Fatalf("expected nil session outside Tern, got %T", sess)
	}
}

func TestTernNativeBrandWelcomeToolAndCleanFooter(t *testing.T) {
	host := terntest.NewHost(t)
	sess := host.OpenReady(Frontend(), nil)

	st, ok := sess.(fe.StructuredTranscriptSession)
	if !ok {
		t.Fatalf("native session does not implement fe.StructuredTranscriptSession")
	}
	opts := st.StructuredTranscript()
	if !opts.Toasts || !opts.AssistantTurns || !opts.FormCards {
		t.Fatalf("StructuredTranscript = %+v, want all true", opts)
	}

	ops := host.ApplyOps(
		fe.Op{
			Kind:   fe.Insert,
			Region: fe.RegionDock,
			ID:     "footer",
			Index:  0,
			Node: fe.Footer{
				Model:             "gpt-6.1-sol",
				Cwd:               "/tmp/work",
				ExtensionStatuses: []string{"   "},
			},
		},
		fe.Op{
			Kind:   fe.Insert,
			Region: fe.RegionMain,
			ID:     "header",
			Index:  0,
			Node: fe.Lines{
				Lines: []string{"  pig v0.9.0", "  ctrl+o expand · esc interrupt"},
				Click: &fe.Area{Row: 0, Column: 0, Rows: 2, Columns: 6},
			},
		},
		fe.Op{
			Kind:   fe.Insert,
			Region: fe.RegionMain,
			ID:     "tool.bash.1",
			Index:  1,
			Node: fe.ToolCard{
				Name:      "bash",
				Status:    fe.ToolDone,
				Arguments: map[string]any{"command": "rex whoami --json"},
				Output:    `{"session":"dev","pane":"1"}`,
				Elapsed:   80 * time.Millisecond,
			},
		},
	)

	welcomes := terntest.NodesByRole(ops, "rex.welcome")
	if len(welcomes) != 1 {
		t.Fatalf("expected 1 rex.welcome card, got %d in %s", len(welcomes), mustMarshalRex(t, ops))
	}
	if head := terntest.StringProp(welcomes[0], "head"); !strings.Contains(head, rexBrandName) {
		t.Fatalf("welcome head = %q, want %q", head, rexBrandName)
	}

	wire := mustMarshalRex(t, ops)
	if !strings.Contains(wire, "rex whoami --json") {
		t.Fatalf("expected bash tool card command in wire ops, got: %s", wire)
	}
	if ignored := host.IgnoredActions(); len(ignored) != 0 {
		t.Fatalf("IgnoredActions = %+v, want empty", ignored)
	}
}
