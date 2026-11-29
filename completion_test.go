package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunCompletion(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"completion", "zsh"}, strings.NewReader(""), &stdout, &stderr); code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "--json=") || !strings.Contains(stdout.String(), `_files -g "*.json"`) {
		t.Fatalf("zsh completion script missing --json file completion:\n%s", stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"completion", "bash"}, strings.NewReader(""), &stdout, &stderr); code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "--json=") || !strings.Contains(stdout.String(), "*.json") {
		t.Fatalf("bash completion script missing --json file completion:\n%s", stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"completion"}, strings.NewReader(""), &stdout, &stderr); code != 2 {
		t.Fatalf("exit %d, want 2", code)
	}
}

func TestBashCompletionAfterEquals(t *testing.T) {
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("bash is not installed")
	}

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "filename.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "nested"), 0o755); err != nil {
		t.Fatal(err)
	}

	script := bashCompletion + `
cd "$1"
COMP_WORDS=(gentfvars --json=f)
COMP_CWORD=1
COMP_LINE="gentfvars --json=f"
COMP_POINT=${#COMP_LINE}
_gentfvars_complete
printf '%s\n' "${COMPREPLY[@]}"
`
	cmd := exec.Command("bash", "-c", script, "bash", dir)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("bash completion failed: %s\n%s", err, out)
	}
	got := string(out)
	if !strings.Contains(got, "--json=filename.json") {
		t.Fatalf("completion output %q", got)
	}
	if strings.Contains(got, "notes.txt") {
		t.Fatalf("non-json file was offered: %q", got)
	}
}
