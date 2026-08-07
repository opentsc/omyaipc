package config

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/opentsc/omyaipc/internal/schema"
)

var safeTokenPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._+:-]{0,127}$`)
var digestPattern = regexp.MustCompile(`^[0-9a-f]{64}$`)

func isPlanAction(action string) bool {
	switch action {
	case "observe", "configure", "install", "upgrade", "uninstall":
		return true
	default:
		return false
	}
}

func validateDependencies(dependencies []string, field string) error {
	seen := make(map[string]struct{}, len(dependencies))
	for _, dependency := range dependencies {
		if !safeTokenPattern.MatchString(dependency) {
			return schema.Reject(field, "dependency id is unsafe or empty")
		}
		if _, duplicate := seen[dependency]; duplicate {
			return schema.Reject(field, "duplicate dependency id")
		}
		seen[dependency] = struct{}{}
	}
	return nil
}

func validateDigest(digest, field string) error {
	if !strings.HasPrefix(digest, "sha256:") || !digestPattern.MatchString(strings.TrimPrefix(digest, "sha256:")) {
		return schema.Reject(field, "digest must use sha256:<value>")
	}
	return nil
}

func validateVersion(version, field string, required bool) error {
	if version == "" {
		if required {
			return schema.Reject(field, "version is required")
		}
		return nil
	}
	if !safeTokenPattern.MatchString(version) || strings.Contains(version, "/") {
		return schema.Reject(field, "version is unsafe")
	}
	return nil
}

func validateKind(kind, expected string) error {
	if kind != "" && kind != expected {
		return schema.Reject("kind", "document kind does not match loader")
	}
	return nil
}

func validateDependencyCycles(steps []PlanStep) error {
	stepIndexes := make(map[string]int, len(steps))
	for index, step := range steps {
		stepIndexes[step.ID] = index
	}

	state := make(map[string]uint8, len(steps))
	stack := make([]string, 0, len(steps))
	stackIndexes := make(map[string]int, len(steps))
	var visit func(string) error
	visit = func(stepID string) error {
		state[stepID] = 1
		stackIndexes[stepID] = len(stack)
		stack = append(stack, stepID)
		step := steps[stepIndexes[stepID]]
		for _, dependency := range step.DependsOn {
			switch state[dependency] {
			case 0:
				if err := visit(dependency); err != nil {
					return err
				}
			case 1:
				cycle := append([]string(nil), stack[stackIndexes[dependency]:]...)
				cycle = append(cycle, dependency)
				field := fmt.Sprintf("steps[%d].depends_on", stepIndexes[stepID])
				return schema.Reject(field, "dependency cycle: "+strings.Join(cycle, " -> "))
			}
		}
		stack = stack[:len(stack)-1]
		delete(stackIndexes, stepID)
		state[stepID] = 2
		return nil
	}

	for _, step := range steps {
		if state[step.ID] == 0 {
			if err := visit(step.ID); err != nil {
				return err
			}
		}
	}
	return nil
}
