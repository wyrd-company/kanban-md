package task

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadRejectsPresentInvalidRepositoryDeclarations(t *testing.T) {
	tests := []struct {
		name        string
		declaration string
	}{
		{name: "empty list", declaration: "repos: []"},
		{name: "null", declaration: "repos:"},
		{name: "scalar", declaration: "repos: sample-alpha"},
		{name: "duplicate", declaration: "repos: [sample-alpha, sample-alpha]"},
		{name: "invalid identifier", declaration: "repos: [../outside]"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "001-invalid-scope.md")
			source := "---\nid: 1\ntitle: Invalid scope\nstatus: backlog\npriority: medium\ncreated: 2026-01-01T00:00:00Z\nupdated: 2026-01-01T00:00:00Z\n" + test.declaration + "\n---\n"
			if err := os.WriteFile(path, []byte(source), 0o600); err != nil {
				t.Fatalf("write fixture: %v", err)
			}
			if _, err := Read(path); err == nil || (!strings.Contains(err.Error(), "repos") && !strings.Contains(err.Error(), "repository")) {
				t.Fatalf("Read() error = %v, want named repository-scope error", err)
			}
		})
	}
}

func TestWriteRejectsInvalidRepositoryScope(t *testing.T) {
	task := newTestTask("Invalid scope")
	task.Repos = []string{}
	if err := Write(filepath.Join(t.TempDir(), "001-invalid-scope.md"), task); err == nil {
		t.Fatal("Write() accepted an empty repository scope")
	}
}
