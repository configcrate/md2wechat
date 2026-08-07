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
	var stdout, stderr bytes.Buffer
	code := run(args, &stdout, &stderr)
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
