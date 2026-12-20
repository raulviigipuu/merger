package core

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestCopyFileTo verifies that the contents of a known text file
// are correctly streamed into an in-memory buffer.
func TestCopyFileTo(t *testing.T) {
	var buf bytes.Buffer
	err := copyFileTo(&buf, filepath.Join(BasePath, "sample.txt"))
	if err != nil {
		t.Fatalf("copyFileTo failed: %v", err)
	}
	if buf.Len() == 0 {
		t.Errorf("Expected content, got empty buffer")
	}
}

// TestCollectTextFilesRecursive verifies that text files are collected
// correctly from a nested directory structure, and no unexpected files are included.
func TestCollectTextFilesRecursive(t *testing.T) {
	var files []string
	seen := make(map[string]struct{})
	root := filepath.Join(BasePath, "nested")
	err := collectTextFilesRecursive(root, "", seen, &files)
	if err != nil {
		t.Fatalf("collectTextFilesRecursive failed: %v", err)
	}

	expected := map[string]bool{
		filepath.Join(root, "sub.md"): true,
	}

	for _, f := range files {
		if !expected[f] {
			t.Errorf("Unexpected file collected: %s", f)
		}
		delete(expected, f)
	}

	for f := range expected {
		t.Errorf("Expected file missing: %s", f)
	}
}

func TestRunSkipsOutputFileGitDirAndDuplicates(t *testing.T) {
	root := t.TempDir()
	noteFile := filepath.Join(root, "note.txt")
	outFile := filepath.Join(root, "out.txt")
	gitDir := filepath.Join(root, ".git")

	if err := os.MkdirAll(gitDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(noteFile, []byte("hello world"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(outFile, []byte("stale previous output"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(gitDir, "config"), []byte("[core]\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Pass both the directory and a file inside it; out.txt already exists inside root.
	if err := Run([]string{root, noteFile}, outFile); err != nil {
		t.Fatalf("Run failed: %v", err)
	}

	merged, err := os.ReadFile(outFile)
	if err != nil {
		t.Fatalf("ReadFile(outFile) failed: %v", err)
	}
	content := string(merged)

	if strings.Count(content, "hello world") != 1 {
		t.Fatalf("expected note.txt content exactly once, got:\n%s", content)
	}
	if strings.Contains(content, "stale previous output") {
		t.Fatalf("output file should not have been merged into itself:\n%s", content)
	}
	if strings.Contains(content, "[core]") {
		t.Fatalf(".git directory should have been skipped:\n%s", content)
	}
}
