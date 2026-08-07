package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func runCLI(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	return runCLIIter(t, true, args...)
}

// runCLIIter runs the CLI with an explicit terminal flag (false simulates
// drag-and-drop or double-click launch).
func runCLIIter(t *testing.T, interactive bool, args ...string) (int, string, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := run(args, &stdout, &stderr, interactive)
	return code, stdout.String(), stderr.String()
}

func writeTempMD(t *testing.T, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "article.md")
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestRunToStdout(t *testing.T) {
	p := writeTempMD(t, "# Hello\n\nWorld text.\n")
	code, stdout, stderr := runCLI(t, p)
	if code != 0 {
		t.Fatalf("exit = %d, stderr: %s", code, stderr)
	}
	if !strings.Contains(stdout, "<h1") || !strings.Contains(stdout, "Hello") {
		t.Errorf("stdout should contain rendered HTML, got:\n%s", stdout)
	}
	if strings.Contains(stdout, "<!DOCTYPE") {
		t.Errorf("fragment mode should not include document wrapper:\n%s", stdout)
	}
}

func TestRunToFile(t *testing.T) {
	p := writeTempMD(t, "# Hello\n")
	out := filepath.Join(t.TempDir(), "out.html")
	code, stdout, _ := runCLI(t, p, "-o", out)
	if code != 0 {
		t.Fatalf("exit = %d", code)
	}
	if stdout != "" {
		t.Errorf("file mode should not write HTML to stdout, got: %s", stdout)
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "<h1") {
		t.Errorf("output file missing content: %s", data)
	}
}

func TestRunStandalone(t *testing.T) {
	p := writeTempMD(t, "# Hello\n")
	code, stdout, _ := runCLI(t, p, "--standalone")
	if code != 0 {
		t.Fatalf("exit = %d", code)
	}
	if !strings.Contains(stdout, "<!DOCTYPE html>") {
		t.Errorf("standalone mode should emit a full document:\n%s", stdout)
	}
}

func TestRunMissingInput(t *testing.T) {
	code, _, stderr := runCLI(t, filepath.Join(t.TempDir(), "nope.md"))
	if code != 1 {
		t.Errorf("missing file should exit 1, got %d", code)
	}
	if !strings.Contains(stderr, "error:") {
		t.Errorf("expected error message, got: %s", stderr)
	}
}

func TestRunUsage(t *testing.T) {
	code, _, _ := runCLI(t)
	if code != 2 {
		t.Errorf("no args should exit 2, got %d", code)
	}
	code, _, stderr := runCLI(t, "--help")
	if code != 0 {
		t.Errorf("--help should exit 0, got %d", code)
	}
	if !strings.Contains(stderr, "用法") && !strings.Contains(stderr, "Usage") {
		t.Errorf("help should be bilingual, got: %s", stderr)
	}
}

func TestRunVersion(t *testing.T) {
	code, stdout, _ := runCLI(t, "--version")
	if code != 0 {
		t.Errorf("--version should exit 0, got %d", code)
	}
	if strings.TrimSpace(stdout) == "" {
		t.Error("version should print a version string")
	}
}

func TestRunNonInteractiveAutoFile(t *testing.T) {
	// Simulates dragging a .md file onto the executable: no terminal, so
	// the HTML is written next to the source file instead of stdout.
	orig := showMessage
	showMessage = func(string, string) {}
	defer func() { showMessage = orig }()

	dir := t.TempDir()
	input := filepath.Join(dir, "dragged.md")
	if err := os.WriteFile(input, []byte("# Dragged\n\nContent.\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	code, stdout, _ := runCLIIter(t, false, input)
	if code != 0 {
		t.Fatalf("exit = %d", code)
	}
	if stdout != "" {
		t.Errorf("non-interactive mode should not write to stdout, got: %s", stdout)
	}
	outFile := filepath.Join(dir, "dragged.html")
	data, err := os.ReadFile(outFile)
	if err != nil {
		t.Fatalf("expected auto-written html next to input: %v", err)
	}
	s := string(data)
	if !strings.Contains(s, "<h1") || !strings.Contains(s, "Dragged") {
		t.Errorf("auto-written file has wrong content: %s", s)
	}
	// The auto-written file must be the preview page with a copy button,
	// because drag-and-drop users never see a terminal.
	if !strings.Contains(s, "copyHtml") || !strings.Contains(s, "复制排版代码") {
		t.Errorf("auto-written file should include the copy button: %s", s)
	}
}

func TestRunNonInteractiveExplicitOutWins(t *testing.T) {
	// Even without a terminal, an explicit -o must be honored.
	dir := t.TempDir()
	input := filepath.Join(dir, "a.md")
	out := filepath.Join(dir, "custom.html")
	if err := os.WriteFile(input, []byte("# A\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, _, _ := runCLIIter(t, false, input, "-o", out)
	if code != 0 {
		t.Fatalf("exit = %d", code)
	}
	if _, err := os.Stat(out); err != nil {
		t.Errorf("-o should be honored in non-interactive mode: %v", err)
	}
	// No auto-file should be created next to the input.
	if _, err := os.Stat(filepath.Join(dir, "a.html")); !os.IsNotExist(err) {
		t.Errorf("auto-file should not be created when -o is given")
	}
}

func TestRunDoubleClickNoArgs(t *testing.T) {
	// Double-clicking the exe with no args and no terminal should exit
	// cleanly (it shows a popup instead of an invisible usage dump).
	orig := showMessage
	showMessage = func(string, string) {}
	defer func() { showMessage = orig }()

	code, _, _ := runCLIIter(t, false)
	if code != 0 {
		t.Errorf("double-click with no args should exit 0, got %d", code)
	}
}

func TestDecideOutputMode(t *testing.T) {
	cases := []struct {
		name        string
		outFile     string
		interactive bool
		want        outputMode
	}{
		{"explicit file wins", "out.html", true, modeFile},
		{"explicit file wins non-interactive", "out.html", false, modeFile},
		{"terminal gets stdout", "", true, modeStdout},
		{"drag-and-drop auto-writes", "", false, modeAutoFile},
	}
	for _, c := range cases {
		if got := decideOutputMode(c.outFile, c.interactive); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}
