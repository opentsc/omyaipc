// Package skillcheck verifies the shape of the OMyAIPC OpenCode skill
// shipped under .opencode/skills/omyaipc-maintenance/. The assertions are
// intentionally narrow: the skill directory exists, frontmatter parses, the
// name matches the directory, the description is non-empty, and each
// reference listed in SKILL.md has a matching file on disk. The public-safety
// scanner is invoked separately by cmd/publicscan and scripts/scan-all-commit-trees.sh.
package skillcheck

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	skillRelativeDir  = ".opencode/skills/omyaipc-maintenance"
	skillName         = "omyaipc-maintenance"
	requiredReference = "references/onboarding.md"
)

var requiredReferences = []string{
	"references/onboarding.md",
	"references/member-lifecycle.md",
	"references/safety.md",
	"references/troubleshooting.md",
}

func TestSkillShape(t *testing.T) {
	root := repositoryRoot(t)
	skillDir := filepath.Join(root, skillRelativeDir)
	if stat, err := os.Stat(skillDir); err != nil {
		t.Fatalf("skill directory missing: %v", err)
	} else if !stat.IsDir() {
		t.Fatalf("skill path is not a directory: %s", skillDir)
	}

	skillPath := filepath.Join(skillDir, "SKILL.md")
	content, err := os.ReadFile(skillPath)
	if err != nil {
		t.Fatalf("read SKILL.md: %v", err)
	}
	if len(content) == 0 {
		t.Fatalf("SKILL.md is empty")
	}

	frontmatter, err := parseFrontmatter(string(content))
	if err != nil {
		t.Fatalf("parse frontmatter: %v", err)
	}
	if got, want := frontmatter["name"], skillName; got != want {
		t.Errorf("frontmatter name = %q, want %q", got, want)
	}
	description := strings.TrimSpace(frontmatter["description"])
	if description == "" {
		t.Fatalf("frontmatter description is empty")
	}
	if !hasTriggerKeyword(description) {
		t.Errorf("description lacks a recognised trigger keyword; add at least one of: %s", strings.Join(triggerKeywords, ", "))
	}

	for _, relative := range requiredReferences {
		path := filepath.Join(skillDir, relative)
		if stat, err := os.Stat(path); err != nil {
			t.Errorf("required reference missing: %s", relative)
		} else if stat.Size() == 0 {
			t.Errorf("required reference is empty: %s", relative)
		}
	}
}

// parseFrontmatter extracts the first YAML-style frontmatter block delimited
// by lines containing only "---". Keys map to their literal string value with
// leading and trailing whitespace removed; this is enough for the narrow keys
// the skill uses and avoids pulling in a YAML dependency.
func parseFrontmatter(content string) (map[string]string, error) {
	lines := strings.Split(content, "\n")
	if len(lines) == 0 || strings.TrimSpace(lines[0]) != "---" {
		return nil, errMissingOpening
	}
	end := -1
	for index := 1; index < len(lines); index++ {
		if strings.TrimSpace(lines[index]) == "---" {
			end = index
			break
		}
	}
	if end < 0 {
		return nil, errMissingClosing
	}
	values := make(map[string]string)
	for _, line := range lines[1:end] {
		trimmed := strings.TrimRight(line, " \t")
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		separator := strings.Index(trimmed, ":")
		if separator <= 0 {
			continue
		}
		key := strings.TrimSpace(trimmed[:separator])
		value := strings.TrimSpace(trimmed[separator+1:])
		value = strings.Trim(value, "\"'")
		values[key] = value
	}
	return values, nil
}

type frontmatterError string

func (e frontmatterError) Error() string { return string(e) }

const (
	errMissingOpening frontmatterError = "frontmatter must start with ---"
	errMissingClosing frontmatterError = "frontmatter must end with ---"
)

// hasTriggerKeyword returns true if the description carries at least one of
// the keywords that the OMyAIPC skill should respond to. Keeping the list in
// one place makes it easy to extend when new triggers are added.
var triggerKeywords = []string{
	"OMyAIPC", "omyaipc", "doctor", "discover", "inventory", "member",
	"manifest", "observed-report", "canonical-plan", "onboarding",
	"troubleshoot", "install", "uninstall", "upgrade",
	"安装", "卸载", "升级", "运维",
}

func hasTriggerKeyword(description string) bool {
	lower := strings.ToLower(description)
	for _, keyword := range triggerKeywords {
		if strings.Contains(lower, strings.ToLower(keyword)) {
			return true
		}
	}
	return false
}

// repositoryRoot walks up from the test working directory until it finds a
// directory containing go.mod. Tests run in the package directory, so one or
// two ascents are enough.
func repositoryRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	for i := 0; i < 6; i++ {
		candidate := filepath.Join(dir, "go.mod")
		if _, err := os.Stat(candidate); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	t.Fatalf("could not locate go.mod from %s", dir)
	return ""
}
