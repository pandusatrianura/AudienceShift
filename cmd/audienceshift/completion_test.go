package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestGenerateCompletion(t *testing.T) {
	shells := []string{"bash", "zsh", "fish", "powershell", "ps", "pwsh"}

	for _, sh := range shells {
		script, err := generateCompletion(sh)
		if err != nil {
			t.Fatalf("generateCompletion(%q) returned error: %v", sh, err)
		}
		if len(script) == 0 {
			t.Errorf("expected non-empty script for shell %q", sh)
		}
		if !strings.Contains(script, "audienceshift") {
			t.Errorf("expected script for %q to reference audienceshift", sh)
		}
		if !strings.Contains(script, "lemonsqueezy:order_created") {
			t.Errorf("expected script for %q to contain preset lemonsqueezy:order_created", sh)
		}
	}

	_, err := generateCompletion("unsupported_shell")
	if err == nil {
		t.Errorf("expected error for unsupported shell, got nil")
	}
}

func TestPrintCompletionUsage(t *testing.T) {
	var buf bytes.Buffer
	printCompletionUsage(&buf)
	out := buf.String()
	if !strings.Contains(out, "audienceshift completion [bash|zsh|fish|powershell]") {
		t.Errorf("unexpected usage output: %s", out)
	}
}
