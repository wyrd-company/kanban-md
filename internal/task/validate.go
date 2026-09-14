package task

import (
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/antopolskiy/kanban-md/internal/clierr"
)

var repositoryIdentifier = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

// ValidateRepositories checks that a present repository scope is non-empty,
// contains valid identifiers, and does not repeat an identifier.
func ValidateRepositories(repos []string) error {
	if len(repos) == 0 {
		return clierr.New(clierr.InvalidInput, "repos must contain at least one repository identifier")
	}

	seen := make(map[string]struct{}, len(repos))
	for _, repo := range repos {
		if !repositoryIdentifier.MatchString(repo) {
			return clierr.Newf(clierr.InvalidInput, "invalid repository identifier %q", repo).
				WithDetails(map[string]any{"repository": repo})
		}
		if _, exists := seen[repo]; exists {
			return clierr.Newf(clierr.InvalidInput, "duplicate repository identifier %q", repo).
				WithDetails(map[string]any{"repository": repo})
		}
		seen[repo] = struct{}{}
	}

	return nil
}

// ValidateStatus checks that a status is in the allowed list.
func ValidateStatus(status string, allowed []string) error {
	for _, s := range allowed {
		if s == status {
			return nil
		}
	}
	return clierr.Newf(clierr.InvalidStatus, "invalid status %q", status).
		WithDetails(map[string]any{
			"status":  status,
			"allowed": allowed,
		})
}

// ValidatePriority checks that a priority is in the allowed list.
func ValidatePriority(priority string, allowed []string) error {
	for _, p := range allowed {
		if p == priority {
			return nil
		}
	}
	return clierr.Newf(clierr.InvalidPriority, "invalid priority %q", priority).
		WithDetails(map[string]any{
			"priority": priority,
			"allowed":  allowed,
		})
}

// ValidateDate returns a CLIError for invalid date input.
func ValidateDate(field, input string, err error) *clierr.Error {
	return clierr.Newf(clierr.InvalidDate, "invalid %s date: %v", field, err).
		WithDetails(map[string]any{
			"field": field,
			"input": input,
		})
}

// ValidateTaskID returns a CLIError for invalid task ID input.
func ValidateTaskID(input string) *clierr.Error {
	return clierr.Newf(clierr.InvalidTaskID, "invalid task ID %q", input).
		WithDetails(map[string]any{"input": input})
}

// ValidateSelfReference returns a CLIError for self-referencing dependency.
func ValidateSelfReference(id int) *clierr.Error {
	return clierr.Newf(clierr.SelfReference, "task cannot depend on itself (ID %d)", id).
		WithDetails(map[string]any{"id": id})
}

// ValidateDependencyNotFound returns a CLIError for missing dependency.
func ValidateDependencyNotFound(depID int) *clierr.Error {
	return clierr.Newf(clierr.DependencyNotFound, "dependency task #%d not found", depID).
		WithDetails(map[string]any{"id": depID})
}

// ValidateParentCycle returns a CLIError for a parent link that would close a
// ring in the parent tree. chain names the ring, starting and ending at the
// task being edited.
func ValidateParentCycle(chain []int) *clierr.Error {
	return clierr.Newf(clierr.CircularReference,
		"parent would create a cycle (%s)", formatIDChain(chain)).
		WithDetails(map[string]any{"chain": chain})
}

// ValidateDependencyCycle returns a CLIError for a dependency that would close
// a ring in the depends_on graph, leaving every task on it permanently blocked.
func ValidateDependencyCycle(chain []int) *clierr.Error {
	return clierr.Newf(clierr.CircularReference,
		"dependency would create a cycle (%s)", formatIDChain(chain)).
		WithDetails(map[string]any{"chain": chain})
}

// formatIDChain renders a task ID chain as "#1 → #2 → #1".
func formatIDChain(chain []int) string {
	parts := make([]string, 0, len(chain))
	for _, id := range chain {
		parts = append(parts, "#"+strconv.Itoa(id))
	}
	return strings.Join(parts, " → ")
}

// ValidateWIPLimit returns a CLIError for WIP limit violations.
func ValidateWIPLimit(status string, limit, current int) *clierr.Error {
	return clierr.Newf(clierr.WIPLimitExceeded,
		"WIP limit reached for %q (%d/%d)", status, current, limit).
		WithDetails(map[string]any{
			"status":  status,
			"limit":   limit,
			"current": current,
		})
}

// ValidateBoundaryError returns a CLIError for boundary moves.
func ValidateBoundaryError(id int, status, direction string) *clierr.Error {
	return clierr.Newf(clierr.BoundaryError,
		"task #%d is already at the %s status (%s)", id, direction, status).
		WithDetails(map[string]any{
			"id":        id,
			"status":    status,
			"direction": direction,
		})
}

// ValidateClass checks that a class is in the allowed list.
func ValidateClass(class string, allowed []string) error {
	for _, c := range allowed {
		if c == class {
			return nil
		}
	}
	return clierr.Newf(clierr.InvalidClass, "invalid class %q", class).
		WithDetails(map[string]any{
			"class":   class,
			"allowed": allowed,
		})
}

// ValidateClaimRequired returns a CLIError when a status requires --claim but none was provided.
func ValidateClaimRequired(status string) *clierr.Error {
	return clierr.Newf(clierr.ClaimRequired,
		"status %q requires --claim <name> (run 'agent-name' to generate one)", status).
		WithDetails(map[string]any{
			"status": status,
		})
}

// ValidateTaskClaimed returns a CLIError when a task is claimed by another agent.
func ValidateTaskClaimed(id int, claimedBy, remaining string) *clierr.Error {
	return clierr.Newf(clierr.TaskClaimed,
		"task #%d is claimed by %q (expires in %s). If this is you, add: --claim %s",
		id, claimedBy, remaining, claimedBy).
		WithDetails(map[string]any{
			"id":         id,
			"claimed_by": claimedBy,
			"remaining":  remaining,
		})
}

// ValidateClassWIPExceeded returns a CLIError for class-level WIP limit violations.
func ValidateClassWIPExceeded(class string, limit, current int) *clierr.Error {
	return clierr.Newf(clierr.ClassWIPExceeded,
		"%s WIP limit reached (%d/%d board-wide)", class, current, limit).
		WithDetails(map[string]any{
			"class":   class,
			"limit":   limit,
			"current": current,
		})
}

// CheckClaim verifies that a mutating operation is allowed on a claimed task.
// If the task is unclaimed, claimed by the same agent, or expired, the operation
// proceeds. Otherwise, returns a TaskClaimed error.
func CheckClaim(t *Task, claimant string, timeout time.Duration) error {
	if t.ClaimedBy == "" {
		return nil
	}
	if t.ClaimedBy == claimant && claimant != "" {
		return nil
	}
	if timeout > 0 && t.ClaimedAt != nil && time.Since(*t.ClaimedAt) > timeout {
		t.ClaimedBy = ""
		t.ClaimedAt = nil
		return nil
	}
	remaining := "unknown"
	if timeout > 0 && t.ClaimedAt != nil {
		remaining = (timeout - time.Since(*t.ClaimedAt)).Truncate(time.Minute).String()
	}
	return ValidateTaskClaimed(t.ID, t.ClaimedBy, remaining)
}

// ValidateDependencyIDs checks that all dependency IDs exist and none are self-referencing.
func ValidateDependencyIDs(tasksDir string, selfID int, ids []int) error {
	for _, depID := range ids {
		if depID == selfID {
			return ValidateSelfReference(depID)
		}
		if _, err := FindByID(tasksDir, depID); err != nil {
			return ValidateDependencyNotFound(depID)
		}
	}
	return nil
}

// FormatDueDate returns a CLIError for invalid due date input.
func FormatDueDate(input string, err error) *clierr.Error {
	return ValidateDate("due", input, err)
}
