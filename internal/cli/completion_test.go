package cli

import (
	"os"
	"strings"
	"testing"
)

func TestCompletionScripts(t *testing.T) {
	for shell, want := range map[string]string{
		"fish": "command fpn $args --generate-shell-completion",
		"bash": "complete ",
		"zsh":  "compdef ",
	} {
		t.Run(shell, func(t *testing.T) {
			out, _, err := run(t, "completion", shell)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(out, want) {
				t.Errorf("%s script lacks %q:\n%s", shell, want, out)
			}
		})
	}
}

func TestCompletionUnknownShell(t *testing.T) {
	out, diagnostics, err := run(t, "completion", "pwsh")
	if err == nil || !strings.Contains(err.Error(), "unsupported shell") {
		t.Fatalf("want an unsupported shell error, got %v", err)
	}
	if out != "" || diagnostics != "" {
		t.Fatalf("returned error should be reported only by main: stdout=%q stderr=%q", out, diagnostics)
	}
}

func TestShellCompletion(t *testing.T) {
	out, _, err := run(t, "completion", "--generate-shell-completion")
	if err != nil {
		t.Fatal(err)
	}
	want := "bash:print the bash completion script\nzsh:print the zsh completion script\nfish:print the fish completion script\n"
	if out != want {
		t.Fatalf("got %q, want %q", out, want)
	}
}

func TestRootCompletion(t *testing.T) {
	for _, tt := range []struct {
		name string
		args []string
		want string // prefix of the output; empty means no output, so files
	}{
		{"path", nil, ""},
		{"path after a flag", []string{"-r"}, ""},
		{"path after --", []string{"--", "x"}, ""},
		{"flag", []string{"--re"}, "--recursive:"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			args := append(tt.args, "--generate-shell-completion")
			// urfave completes root flags from os.Args.
			old := os.Args
			os.Args = append([]string{"fpn"}, args...)
			t.Cleanup(func() { os.Args = old })

			out, _, err := run(t, args...)
			if err != nil {
				t.Fatal(err)
			}
			if (tt.want == "") != (out == "") || !strings.HasPrefix(out, tt.want) {
				t.Fatalf("got %q, want prefix %q", out, tt.want)
			}
		})
	}
}
