package e2e_test

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

const (
	repositoryAlpha = "sample-alpha"
	repositoryBeta  = "sample-beta"
)

func TestRepositoryScopeCreateReadReplaceAndClear(t *testing.T) {
	kanbanDir := initBoard(t)

	var created taskJSON
	commandResult := runKanbanJSON(t, kanbanDir, &created, "create", "Prepare seasonal display", "--repos", repositoryAlpha+","+repositoryBeta)
	if commandResult.exitCode != 0 {
		t.Fatalf("create --repos failed: %s", commandResult.stderr)
	}
	assertRepos(t, created.Repos, []string{repositoryAlpha, repositoryBeta})

	var shown taskJSON
	runKanbanJSON(t, kanbanDir, &shown, "show", "1")
	assertRepos(t, shown.Repos, []string{repositoryAlpha, repositoryBeta})

	var listed []taskJSON
	runKanbanJSON(t, kanbanDir, &listed, "list")
	if len(listed) != 1 {
		t.Fatalf("list returned %d tasks, want 1", len(listed))
	}
	assertRepos(t, listed[0].Repos, []string{repositoryAlpha, repositoryBeta})

	var replaced taskJSON
	runKanbanJSON(t, kanbanDir, &replaced, "edit", "1", "--repos", "sample-gamma")
	assertRepos(t, replaced.Repos, []string{"sample-gamma"})

	var cleared map[string]any
	runKanbanJSON(t, kanbanDir, &cleared, "edit", "1", "--clear-repos")
	if _, exists := cleared["repos"]; exists {
		t.Fatalf("cleared JSON contains repos: %v", cleared["repos"])
	}
	source, err := os.ReadFile(replaced.File)
	if err != nil {
		t.Fatalf("read cleared task: %v", err)
	}
	if strings.Contains(string(source), "\nrepos:") {
		t.Fatalf("cleared task still contains repos declaration:\n%s", source)
	}
}

func TestRepositoryScopeIsOptional(t *testing.T) {
	kanbanDir := initBoard(t)
	mustCreateTask(t, kanbanDir, "Catalog unassigned items")

	commandResult := runKanban(t, kanbanDir, "show", "1", "--json")
	if commandResult.exitCode != 0 {
		t.Fatalf("show failed: %s", commandResult.stderr)
	}
	var shown map[string]json.RawMessage
	if err := json.Unmarshal([]byte(commandResult.stdout), &shown); err != nil {
		t.Fatalf("decode show output: %v", err)
	}
	if _, exists := shown["repos"]; exists {
		t.Fatal("task without repository scope emitted repos")
	}
}

func TestRepositoryScopeRejectsInvalidDeclarations(t *testing.T) {
	tests := []struct {
		name  string
		value string
	}{
		{name: "empty", value: ""},
		{name: "duplicate", value: repositoryAlpha + "," + repositoryAlpha},
		{name: "path", value: "../outside"},
		{name: "owner path", value: "sample-owner/sample-repository"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			kanbanDir := initBoard(t)
			errorResponse := runKanbanJSONError(t, kanbanDir, "create", "Invalid scope", "--repos", test.value)
			if errorResponse.Code != codeInvalidInput {
				t.Fatalf("code = %q, want %q; error = %q", errorResponse.Code, codeInvalidInput, errorResponse.Error)
			}
		})
	}
}

func TestRepositoryScopeSetAndClearConflict(t *testing.T) {
	kanbanDir := initBoard(t)
	mustCreateTask(t, kanbanDir, "Conflict target", "--repos", repositoryAlpha)

	errorResponse := runKanbanJSONError(t, kanbanDir, "edit", "1", "--repos", repositoryBeta, "--clear-repos")
	if errorResponse.Code != codeStatusConflict {
		t.Fatalf("code = %q, want %q", errorResponse.Code, codeStatusConflict)
	}
}

func assertRepos(t *testing.T, got, want []string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("repos = %v, want %v", got, want)
	}
	for index := range want {
		if got[index] != want[index] {
			t.Fatalf("repos = %v, want %v", got, want)
		}
	}
}
