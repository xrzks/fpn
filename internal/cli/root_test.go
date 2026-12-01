package cli

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// run executes the command with captured output, as main would.
func run(t *testing.T, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	var out, diagnostics bytes.Buffer
	cmd := New("test")
	cmd.Writer, cmd.ErrWriter = &out, &diagnostics
	err = cmd.Run(context.Background(), append([]string{"fpn"}, args...))
	return out.String(), diagnostics.String(), err
}

func TestHelp(t *testing.T) {
	for _, flag := range []string{"--help", "-h"} {
		t.Run(flag, func(t *testing.T) {
			out, diagnostics, err := run(t, flag)
			if err != nil {
				t.Fatal(err)
			}
			for _, want := range []string{"fpn", "normalize file and directory names", "<path>", "--dry-run", "--recursive", "-r", "--help", "--version", "leaving all directories unchanged"} {
				if !strings.Contains(out, want) {
					t.Errorf("help missing %q: %s", want, out)
				}
			}
			if diagnostics != "" {
				t.Fatalf("unexpected diagnostics: %s", diagnostics)
			}
		})
	}
}

func TestVersion(t *testing.T) {
	out, diagnostics, err := run(t, "--version")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "test") {
		t.Fatalf("version output %q does not contain the version", out)
	}
	if diagnostics != "" {
		t.Fatalf("unexpected diagnostics: %s", diagnostics)
	}
}

func TestInvalidArguments(t *testing.T) {
	for _, args := range [][]string{nil, {"--unknown"}, {"--dry-run=invalid"}, {"a", "b"}, {""}} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			out, diagnostics, err := run(t, args...)
			if err == nil {
				t.Fatal("expected error")
			}
			if !strings.Contains(err.Error(), "see fpn --help") {
				t.Fatalf("error does not point at --help: %v", err)
			}
			if out != "" || diagnostics != "" {
				t.Fatalf("returned error should be reported only by main: stdout=%q stderr=%q", out, diagnostics)
			}
		})
	}
}

func TestEmptyPathRejectedBeforeMutations(t *testing.T) {
	base := t.TempDir()
	t.Chdir(base)
	if err := os.WriteFile("My File", []byte("original"), 0o644); err != nil {
		t.Fatal(err)
	}

	for _, flags := range [][]string{nil, {"-r"}, {"--dry-run"}, {"--dry-run", "-r"}} {
		for _, paths := range [][]string{{""}, {"My File", ""}, {"", "My File"}, {"My File", "Other File"}, {"My File", "My File"}} {
			args := append([]string{"fpn"}, flags...)
			args = append(args, paths...)
			t.Run(strings.Join(args, "/"), func(t *testing.T) {
				var out, diagnostics bytes.Buffer
				cmd := New("test")
				cmd.Writer, cmd.ErrWriter = &out, &diagnostics
				err := cmd.Run(context.Background(), args)
				want := "path argument must not be empty"
				if len(paths) != 1 {
					want = "exactly one"
				}
				if err == nil || !strings.Contains(err.Error(), want) {
					t.Fatalf("expected %q error, got %v", want, err)
				}
				if out.Len() != 0 || diagnostics.Len() != 0 {
					t.Fatalf("unexpected output: stdout=%q stderr=%q", &out, &diagnostics)
				}
				data, err := os.ReadFile("My File")
				if err != nil || string(data) != "original" {
					t.Fatalf("source changed: content=%q error=%v", data, err)
				}
				if _, err := os.Lstat("my-file"); !errors.Is(err, fs.ErrNotExist) {
					t.Fatalf("unexpected destination: %v", err)
				}
			})
		}
	}
}

func TestRenameFlags(t *testing.T) {
	for _, recursive := range []string{"", "--recursive", "-r"} {
		for _, dry := range []bool{false, true} {
			t.Run(recursive+map[bool]string{true: "/dry", false: "/rename"}[dry], func(t *testing.T) {
				base := t.TempDir()
				root := filepath.Join(base, "Test Dir")
				if err := os.Mkdir(root, 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(root, "Child File"), []byte("content"), 0o644); err != nil {
					t.Fatal(err)
				}
				args := []string{"fpn"}
				if recursive != "" {
					args = append(args, recursive)
				}
				if dry {
					args = append(args, "--dry-run")
				}
				args = append(args, root)
				var out, diagnostics bytes.Buffer
				cmd := New("test")
				cmd.Writer, cmd.ErrWriter = &out, &diagnostics
				if err := cmd.Run(context.Background(), args); err != nil {
					t.Fatal(err)
				}
				wantRoot, wantChild := "test-dir", "Child File"
				if dry || recursive != "" {
					wantRoot = "Test Dir"
				}
				if !dry && recursive != "" {
					wantChild = "child-file"
				}
				content, err := os.ReadFile(filepath.Join(base, wantRoot, wantChild))
				if err != nil || string(content) != "content" {
					t.Fatalf("content=%q error=%v", content, err)
				}
				wantReported := "test-dir"
				if recursive != "" {
					wantReported = "child-file"
				}
				physicalBase, err := filepath.EvalSymlinks(base)
				if err != nil {
					t.Fatal(err)
				}
				if !strings.Contains(out.String(), "ORIGINAL") || !strings.Contains(out.String(), wantReported) || !strings.Contains(out.String(), physicalBase) {
					t.Fatalf("missing rename table: %s", &out)
				}
				if diagnostics.Len() != 0 {
					t.Fatalf("unexpected diagnostics: %s", &diagnostics)
				}
			})
		}
	}
}

func TestEndOfFlags(t *testing.T) {
	base := t.TempDir()
	t.Chdir(base)
	if err := os.WriteFile("-My File", nil, 0o644); err != nil {
		t.Fatal(err)
	}
	var out, diagnostics bytes.Buffer
	cmd := New("test")
	cmd.Writer, cmd.ErrWriter = &out, &diagnostics
	if err := cmd.Run(context.Background(), []string{"fpn", "--", "-My File"}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat("-my-file"); err != nil {
		t.Fatal(err)
	}
}
