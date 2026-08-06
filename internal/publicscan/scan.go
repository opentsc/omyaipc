package publicscan

import (
	"context"
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

type Class string

const (
	ClassCredential    Class = "credential"
	ClassIdentity      Class = "identity"
	ClassAbsolutePath  Class = "absolute-path"
	ClassRawLog        Class = "raw-log"
	ClassForbiddenRoot Class = "forbidden-root"
)

type Finding struct {
	Class  Class
	Path   string
	Line   int
	Detail string
}

func (finding Finding) String() string {
	if finding.Line == 0 {
		return fmt.Sprintf("class=%s path=%s detail=%s", finding.Class, finding.Path, finding.Detail)
	}
	return fmt.Sprintf("class=%s path=%s line=%d detail=%s", finding.Class, finding.Path, finding.Line, finding.Detail)
}

var (
	credentialPattern = regexp.MustCompile(`(?i)\b(?:api[-_ ]?key|access[-_ ]?key|secret|token|password|passwd)\s*[:=]\s*["']?([^\s"',;]{6,})`)
	knownTokenPattern = regexp.MustCompile(`(?i)(?:sk-[a-z0-9]{16,}|gh[pousr]_[a-z0-9]{16,}|akia[0-9a-z]{16}|bearer\s+[a-z0-9._-]{16,})`)
	identityPattern   = regexp.MustCompile(`(?i)\b(?:user(?:name)?|login|host(?:name)?|machine)\s*[:=]\s*["']?([a-z][a-z0-9._-]{2,})`)
	ipPattern         = regexp.MustCompile(`\b(?:25[0-5]|2[0-4][0-9]|1[0-9]{2}|[1-9]?[0-9])(?:\.(?:25[0-5]|2[0-4][0-9]|1[0-9]{2}|[1-9]?[0-9])){3}\b`)
	pathPattern       = regexp.MustCompile(`(?i)(?:^|[\s"'=:(])/(?:home|root|users|mnt|media|volumes|run/user|opt|srv|data)(?:/[a-z0-9._-]+)+`)
)

var forbiddenSegments = map[string]bool{
	".git":         true,
	".omo":         true,
	".evidence":    true,
	"logs":         true,
	"inventory.md": true,
	"backups":      true,
	"runtime":      true,
	"local-state":  true,
}

type detector struct {
	identityValues map[string]bool
}

func Scan(ctx context.Context, root string) ([]Finding, error) {
	absoluteRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, fmt.Errorf("resolve scan root: %w", err)
	}
	d := newDetector()
	findings := make([]Finding, 0)
	err = filepath.WalkDir(absoluteRoot, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return fmt.Errorf("walk %s: %w", path, walkErr)
		}
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("scan canceled: %w", err)
		}
		relativePath, err := filepath.Rel(absoluteRoot, path)
		if err != nil {
			return fmt.Errorf("relativize %s: %w", path, err)
		}
		if relativePath == "." {
			relativePath = filepath.Base(absoluteRoot)
		}
		relativePath = filepath.ToSlash(relativePath)
		if entry.IsDir() && entry.Name() == ".git" {
			return filepath.SkipDir
		}
		findings = append(findings, pathFindings(relativePath, entry)...)
		if entry.IsDir() || entry.Type()&os.ModeSymlink != 0 {
			return nil
		}
		content, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("read %s: %w", relativePath, err)
		}
		for lineNumber, line := range strings.Split(string(content), "\n") {
			findings = append(findings, d.contentFindings(relativePath, lineNumber+1, line)...)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Slice(findings, func(left, right int) bool {
		if findings[left].Path != findings[right].Path {
			return findings[left].Path < findings[right].Path
		}
		if findings[left].Line != findings[right].Line {
			return findings[left].Line < findings[right].Line
		}
		return findings[left].Class < findings[right].Class
	})
	return findings, nil
}

func newDetector() detector {
	values := make(map[string]bool)
	if currentUser, err := user.Current(); err == nil {
		values[filepath.Base(currentUser.Username)] = true
	}
	if home, err := os.UserHomeDir(); err == nil {
		values[filepath.Base(home)] = true
	}
	for _, key := range []string{"USER", "USERNAME", "HOSTNAME", "COMPUTERNAME"} {
		if value := os.Getenv(key); value != "" {
			values[value] = true
		}
	}
	if hostName, err := os.Hostname(); err == nil {
		values[hostName] = true
	}
	return detector{identityValues: values}
}

func pathFindings(relativePath string, entry os.DirEntry) []Finding {
	findings := make([]Finding, 0)
	segments := strings.Split(strings.ToLower(relativePath), "/")
	for _, segment := range segments {
		if forbiddenSegments[segment] {
			findings = append(findings, Finding{Class: ClassForbiddenRoot, Path: relativePath, Detail: "forbidden repository root"})
			break
		}
	}
	lowerPath := strings.ToLower(relativePath)
	if strings.HasSuffix(lowerPath, ".log") || strings.HasSuffix(lowerPath, ".log.json") || strings.HasSuffix(lowerPath, ".jsonl") || containsSegment(segments, "logs") {
		findings = append(findings, Finding{Class: ClassRawLog, Path: relativePath, Detail: "raw log file"})
	}
	if entry.Type()&os.ModeSymlink != 0 {
		findings = append(findings, Finding{Class: ClassForbiddenRoot, Path: relativePath, Detail: "symbolic link"})
	}
	return findings
}

func (d detector) contentFindings(path string, lineNumber int, line string) []Finding {
	findings := make([]Finding, 0)
	if d.matchesCredential(line) {
		findings = append(findings, Finding{Class: ClassCredential, Path: path, Line: lineNumber, Detail: "credential pattern"})
	}
	if d.matchesIdentity(line) || ipPattern.MatchString(line) || d.matchesKnownIdentity(line) {
		findings = append(findings, Finding{Class: ClassIdentity, Path: path, Line: lineNumber, Detail: "user, hostname, or IP address"})
	}
	if pathPattern.MatchString(line) {
		findings = append(findings, Finding{Class: ClassAbsolutePath, Path: path, Line: lineNumber, Detail: "absolute home or mount path"})
	}
	return findings
}

func (d detector) matchesCredential(line string) bool {
	if knownTokenPattern.MatchString(line) {
		return true
	}
	match := credentialPattern.FindStringSubmatch(line)
	return len(match) > 1 && !isPlaceholder(match[1])
}

func (d detector) matchesIdentity(line string) bool {
	match := identityPattern.FindStringSubmatch(line)
	return len(match) > 1 && !isPlaceholder(match[1])
}

func (d detector) matchesKnownIdentity(line string) bool {
	lowerLine := strings.ToLower(line)
	for value := range d.identityValues {
		if len(value) >= 3 && !isPlaceholder(value) && strings.Contains(lowerLine, strings.ToLower(value)) {
			return true
		}
	}
	return false
}

func containsSegment(segments []string, target string) bool {
	for _, segment := range segments {
		if segment == target {
			return true
		}
	}
	return false
}

func isPlaceholder(value string) bool {
	lowerValue := strings.ToLower(strings.TrimSpace(value))
	for _, placeholder := range []string{"redacted", "placeholder", "unknown", "example", "sample", "fixture", "localhost", "none", "null", "user"} {
		if lowerValue == placeholder || strings.HasPrefix(lowerValue, placeholder+".") || strings.HasPrefix(lowerValue, placeholder+"-") {
			return true
		}
	}
	return strings.Contains(lowerValue, "<") || strings.Contains(lowerValue, ">")
}
