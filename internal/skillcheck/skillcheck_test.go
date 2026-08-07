// Package skillcheck verifies the shape of the OMyAIPC project-as-skill
// contract. Assertions stay structural: file paths, exact frontmatter bytes,
// pointer bodies, and machine-loaded host entry files.
package skillcheck

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	canonicalSkillRelativeDir = ".opencode/skills/omyaipc-maintenance"
	canonicalSkillPath        = ".opencode/skills/omyaipc-maintenance/SKILL.md"
	skillName                 = "omyaipc-maintenance"

	expectedCodexAdapterBody  = "\nThis file is a thin portable adapter for Codex. The canonical skill lives at `.opencode/skills/omyaipc-maintenance/SKILL.md` in the project root. Open that file before answering any request; it owns the playbook, the user-facing description, and the local pages under the canonical skill directory. This adapter is a pointer only; it does not duplicate content and it does not own any sub-page. When the canonical skill changes, mirror its frontmatter into this file and leave the body as a pointer.\n"
	expectedClaudeAdapterBody = "\nThis file is a thin portable adapter for Claude Code. The canonical skill lives at `.opencode/skills/omyaipc-maintenance/SKILL.md` in the project root. Open that file before answering any request; it owns the playbook, the user-facing description, and the local pages under the canonical skill directory. This adapter is a pointer only; it does not duplicate content and it does not own any sub-page. When the canonical skill changes, mirror its frontmatter into this file and leave the body as a pointer.\n"
	expectedClaudeFileContent = "@AGENTS.md\n\nUse `.claude/skills/omyaipc-maintenance/SKILL.md` as this session's only OMyAIPC playbook. It is a thin portable adapter; the canonical skill at `.opencode/skills/omyaipc-maintenance/SKILL.md` owns the playbook, the user-facing description, and the local pages under the canonical skill directory. Open the canonical file before answering any request that touches OMyAIPC, registered AI tools, or this repo's governance."
)

var requiredReferences = []string{
	"references/onboarding.md",
	"references/member-lifecycle.md",
	"references/safety.md",
	"references/troubleshooting.md",
	"references/sedimentation.md",
}

var currentDelegationTokens = []string{
	"cmd/schema-check",
	"cmd/publicscan",
}

func TestProjectAsSkillContract(t *testing.T) {
	root := repositoryRoot(t)
	skillDir := filepath.Join(root, canonicalSkillRelativeDir)
	skillPath := filepath.Join(root, canonicalSkillPath)

	t.Run("GivenCanonicalOpenCodeSkill_WhenLoaded_ThenFrontmatterOwnsOMyAIPC", func(t *testing.T) {
		if stat, err := os.Lstat(skillDir); err != nil {
			t.Fatalf("canonical skill directory missing: %v", err)
		} else if stat.Mode()&os.ModeSymlink != 0 || !stat.IsDir() {
			t.Fatalf("canonical skill path is not a regular directory: %s", skillDir)
		}

		content := readRequiredFile(t, skillPath)
		frontmatter, err := parseFrontmatter(string(content))
		if err != nil {
			t.Fatalf("parse canonical frontmatter: %v", err)
		}
		if got, want := frontmatter["name"], skillName; got != want {
			t.Errorf("frontmatter name = %q, want %q", got, want)
		}
		description, ok := frontmatter["description"]
		if !ok {
			t.Fatalf("frontmatter description key is missing")
		}
		description = strings.TrimSpace(description)
		if description == "" {
			t.Fatalf("frontmatter description is empty")
		}
		if !hasTriggerKeyword(description) {
			t.Errorf("description lacks a recognised routing trigger")
		}
	})

	t.Run("GivenCanonicalOpenCodeSkill_WhenRead_ThenDelegatesToCurrentScriptsAndCLI", func(t *testing.T) {
		content := string(readRequiredFile(t, skillPath))
		for _, token := range currentDelegationTokens {
			if !strings.Contains(content, token) {
				t.Errorf("canonical skill missing delegation token: %s", token)
			}
		}
	})

	t.Run("GivenCanonicalOpenCodeSkill_WhenReferencesAreChecked_ThenLifecycleSafetyTroubleshootingAndSedimentationExist", func(t *testing.T) {
		for _, relative := range requiredReferences {
			path := filepath.Join(skillDir, relative)
			if stat, err := os.Lstat(path); err != nil {
				t.Errorf("required reference missing: %s", relative)
			} else if stat.Mode()&os.ModeSymlink != 0 || !stat.Mode().IsRegular() {
				t.Errorf("required reference is not a regular file: %s", relative)
			} else if stat.Size() == 0 {
				t.Errorf("required reference is empty: %s", relative)
			}
		}
	})

	t.Run("GivenPortableAdapters_WhenChecked_ThenTheyMirrorFrontmatterAndPointToCanonicalSkill", func(t *testing.T) {
		canonicalContent := readRequiredFile(t, skillPath)
		if _, err := parseFrontmatter(string(canonicalContent)); err != nil {
			t.Fatalf("parse canonical frontmatter: %v", err)
		}
		canonicalFrontmatter, err := frontmatterBytes(string(canonicalContent))
		if err != nil {
			t.Fatalf("read canonical frontmatter bytes: %v", err)
		}

		for _, adapter := range []struct {
			relative string
			body     string
		}{
			{relative: ".agents/skills/omyaipc-maintenance/SKILL.md", body: expectedCodexAdapterBody},
			{relative: ".claude/skills/omyaipc-maintenance/SKILL.md", body: expectedClaudeAdapterBody},
		} {
			adapterContent := readRequiredFile(t, filepath.Join(root, adapter.relative))
			if _, err := parseFrontmatter(string(adapterContent)); err != nil {
				t.Errorf("parse adapter frontmatter %s: %v", adapter.relative, err)
				continue
			}
			adapterFrontmatter, err := frontmatterBytes(string(adapterContent))
			if err != nil {
				t.Errorf("read adapter frontmatter bytes %s: %v", adapter.relative, err)
				continue
			}
			if !bytes.Equal(adapterFrontmatter, canonicalFrontmatter) {
				t.Errorf("adapter frontmatter bytes mismatch: %s", adapter.relative)
			}
			body, err := bodyWithoutFrontmatter(string(adapterContent))
			if err != nil {
				t.Errorf("read adapter body %s: %v", adapter.relative, err)
				continue
			}
			if got, want := body, adapter.body; got != want {
				t.Errorf("adapter body mismatch: %s\n got: %q\nwant: %q", adapter.relative, got, want)
			}
		}
	})

	t.Run("GivenRootClaudeFile_WhenLoaded_ThenItImportsAgentsInstructions", func(t *testing.T) {
		content := string(readRequiredFile(t, filepath.Join(root, "CLAUDE.md")))
		if got, want := content, expectedClaudeFileContent; got != want {
			t.Errorf("CLAUDE.md content mismatch:\n got: %q\nwant: %q", got, want)
		}
	})
}

// parseFrontmatter extracts the first YAML-style frontmatter block delimited
// by lines containing only "---". Keys map to their literal string value with
// leading and trailing whitespace removed; malformed or duplicate entries are
// rejected without pulling in a YAML dependency.
func parseFrontmatter(content string) (map[string]string, error) {
	lines := strings.Split(content, "\n")
	if len(lines) == 0 || lines[0] != "---" {
		return nil, errMissingOpening
	}
	end := -1
	for index := 1; index < len(lines); index++ {
		if lines[index] == "---" {
			end = index
			break
		}
	}
	if end < 0 {
		return nil, errMissingClosing
	}
	values := make(map[string]string)
	for index, line := range lines[1:end] {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		separator := strings.IndexByte(trimmed, ':')
		if separator <= 0 {
			return nil, fmt.Errorf("%w at line %d: %q", errMalformedLine, index+2, line)
		}
		key := strings.TrimSpace(trimmed[:separator])
		if key == "" {
			return nil, fmt.Errorf("%w at line %d: %q", errMalformedLine, index+2, line)
		}
		if _, exists := values[key]; exists {
			return nil, fmt.Errorf("%w at line %d: %q", errDuplicateKey, index+2, line)
		}
		value := strings.TrimSpace(trimmed[separator+1:])
		value = strings.Trim(value, "\"'")
		values[key] = value
	}
	return values, nil
}

func frontmatterBytes(content string) ([]byte, error) {
	lines := strings.SplitAfter(content, "\n")
	if len(lines) == 0 || strings.TrimSuffix(lines[0], "\n") != "---" {
		return nil, errMissingOpening
	}
	offset := len(lines[0])
	for index := 1; index < len(lines); index++ {
		if strings.TrimSuffix(lines[index], "\n") == "---" {
			end := offset + len(lines[index])
			return []byte(content[:end]), nil
		}
		offset += len(lines[index])
	}
	return nil, errMissingClosing
}

type frontmatterError string

func (e frontmatterError) Error() string { return string(e) }

const (
	errMissingOpening frontmatterError = "frontmatter must start with ---"
	errMissingClosing frontmatterError = "frontmatter must end with ---"
	errMalformedLine  frontmatterError = "frontmatter contains a malformed line"
	errDuplicateKey   frontmatterError = "frontmatter contains a duplicate key"
)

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

func readRequiredFile(t *testing.T, path string) []byte {
	t.Helper()
	info, err := os.Lstat(path)
	if err != nil {
		t.Fatalf("required path missing: %s: %v", filepath.Base(path), err)
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
		t.Fatalf("required path is not a regular file: %s", filepath.Base(path))
	}
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read required path: %s: %v", filepath.Base(path), err)
	}
	if len(content) == 0 {
		t.Fatalf("%s is empty", filepath.Base(path))
	}
	return content
}

func bodyWithoutFrontmatter(content string) (string, error) {
	frontmatter, err := frontmatterBytes(content)
	if err != nil {
		return "", err
	}
	return content[len(frontmatter):], nil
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
