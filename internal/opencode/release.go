package opencode

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const maxArchiveBytes int64 = 256 << 20

var versionPattern = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+$`)

type releaseAsset struct {
	version string
	url     string
	size    int64
	digest  string
}

func ensureDirectoryPath(path string, mode os.FileMode) error {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("resolve directory path: %w", err)
	}
	current := string(filepath.Separator)
	for _, component := range strings.Split(strings.TrimPrefix(absolute, current), string(filepath.Separator)) {
		if component == "" {
			continue
		}
		current = filepath.Join(current, component)
		info, err := os.Lstat(current)
		if errors.Is(err, os.ErrNotExist) {
			if err := os.Mkdir(current, mode); err != nil {
				return fmt.Errorf("create directory %s: %w", current, err)
			}
			info, err = os.Lstat(current)
		}
		if err != nil {
			return fmt.Errorf("inspect directory %s: %w", current, err)
		}
		if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
			return fmt.Errorf("%w: directory %s is not real", ErrSafety, current)
		}
	}
	return nil
}

type releaseResponse struct {
	TagName string `json:"tag_name"`
	Assets  []struct {
		Name               string `json:"name"`
		Size               int64  `json:"size"`
		Digest             string `json:"digest"`
		BrowserDownloadURL string `json:"browser_download_url"`
	} `json:"assets"`
}

func normalizeVersion(raw string) (string, error) {
	normalized := strings.TrimPrefix(raw, "v")
	if !versionPattern.MatchString(normalized) {
		return "", fmt.Errorf("version %q must be x.y.z with optional v prefix", raw)
	}
	return normalized, nil
}

func (manager *Manager) stageRelease(ctx context.Context, requested string) (release stagedRelease, returnErr error) {
	manager.reportProgress("fetch", "resolving", 0, 0)
	asset, err := manager.fetchRelease(ctx, requested)
	if err != nil {
		return stagedRelease{}, err
	}
	if err := ensureDirectoryPath(manager.dataHome, 0o700); err != nil {
		return stagedRelease{}, fmt.Errorf("create XDG data home: %w", err)
	}
	stageRoot, err := os.MkdirTemp(manager.dataHome, ".stage-")
	if err != nil {
		return stagedRelease{}, fmt.Errorf("create release stage: %w", err)
	}
	defer func() {
		if returnErr != nil {
			_ = os.RemoveAll(stageRoot)
		}
	}()
	archivePath := filepath.Join(stageRoot, "release.tar.gz")
	manager.reportProgress("fetch", "downloading", 0, asset.size)
	if err := manager.download(ctx, asset, archivePath); err != nil {
		return stagedRelease{}, err
	}
	manager.reportProgress("fetch", "complete", asset.size, asset.size)
	manager.reportProgress("verify", "running", 0, 1)
	binaryPath, err := extractArchive(archivePath, stageRoot)
	if err != nil {
		return stagedRelease{}, fmt.Errorf("extract release: %w", err)
	}
	if _, err := verifyBinary(ctx, binaryPath, asset.version); err != nil {
		return stagedRelease{}, fmt.Errorf("verify staged release: %w", err)
	}
	if err := os.Remove(archivePath); err != nil {
		return stagedRelease{}, fmt.Errorf("remove staged archive: %w", err)
	}
	manager.reportProgress("verify", "complete", 1, 1)
	return stagedRelease{version: asset.version, digest: asset.digest, path: binaryPath, root: stageRoot}, nil
}

func (manager *Manager) fetchRelease(ctx context.Context, requested string) (releaseAsset, error) {
	requestedVersion := ""
	var err error
	if requested != "" {
		requestedVersion, err = normalizeVersion(requested)
		if err != nil {
			return releaseAsset{}, err
		}
	}
	endpoint := manager.apiBase + "/repos/anomalyco/opencode/releases/latest"
	if requestedVersion != "" {
		endpoint = manager.apiBase + "/repos/anomalyco/opencode/releases/tags/v" + requestedVersion
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return releaseAsset{}, fmt.Errorf("create GitHub release request: %w", err)
	}
	request.Header.Set("Accept", "application/vnd.github+json")
	request.Header.Set("User-Agent", "omyaipc")
	response, err := manager.httpClient.Do(request)
	if err != nil {
		return releaseAsset{}, fmt.Errorf("fetch GitHub release: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return releaseAsset{}, fmt.Errorf("fetch GitHub release: HTTP %s", response.Status)
	}
	var release releaseResponse
	if err := json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(&release); err != nil {
		return releaseAsset{}, fmt.Errorf("decode GitHub release: %w", err)
	}
	resolvedVersion, err := normalizeVersion(release.TagName)
	if err != nil {
		return releaseAsset{}, fmt.Errorf("release tag: %w", err)
	}
	if requestedVersion != "" && requestedVersion != resolvedVersion {
		return releaseAsset{}, fmt.Errorf("release tag resolved to %q, want %q", resolvedVersion, requestedVersion)
	}
	var selected releaseAsset
	for _, asset := range release.Assets {
		if asset.Name != "opencode-linux-x64.tar.gz" {
			continue
		}
		if selected.url != "" {
			return releaseAsset{}, fmt.Errorf("release contains duplicate OpenCode Linux assets")
		}
		if asset.Size <= 0 || asset.Size > maxArchiveBytes {
			return releaseAsset{}, fmt.Errorf("release asset size is invalid")
		}
		if !validDigest(asset.Digest) {
			return releaseAsset{}, fmt.Errorf("release asset digest is invalid")
		}
		if err := validateReleaseURL(asset.BrowserDownloadURL); err != nil {
			return releaseAsset{}, err
		}
		selected = releaseAsset{version: resolvedVersion, url: asset.BrowserDownloadURL, size: asset.Size, digest: asset.Digest}
	}
	if selected.url == "" {
		return releaseAsset{}, fmt.Errorf("release has no exact opencode-linux-x64.tar.gz asset")
	}
	return selected, nil
}

func (manager *Manager) download(ctx context.Context, asset releaseAsset, destination string) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, asset.url, nil)
	if err != nil {
		return fmt.Errorf("create release download request: %w", err)
	}
	request.Header.Set("User-Agent", "omyaipc")
	response, err := manager.httpClient.Do(request)
	if err != nil {
		return fmt.Errorf("download release: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("download release: HTTP %s", response.Status)
	}
	if response.ContentLength >= 0 && response.ContentLength != asset.size {
		return fmt.Errorf("download size %d does not match release size %d", response.ContentLength, asset.size)
	}
	file, err := os.OpenFile(destination, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return fmt.Errorf("create release download: %w", err)
	}
	hasher := sha256.New()
	progress := &downloadProgress{manager: manager, total: asset.size}
	count, copyErr := io.Copy(io.MultiWriter(file, hasher, progress), io.LimitReader(response.Body, maxArchiveBytes+1))
	closeErr := file.Close()
	if copyErr != nil {
		return fmt.Errorf("write release download: %w", copyErr)
	}
	if closeErr != nil {
		return fmt.Errorf("close release download: %w", closeErr)
	}
	if count > maxArchiveBytes || count != asset.size {
		return fmt.Errorf("download size %d does not match release size %d", count, asset.size)
	}
	if "sha256:"+hex.EncodeToString(hasher.Sum(nil)) != asset.digest {
		return fmt.Errorf("download checksum does not match release digest")
	}
	return nil
}

type downloadProgress struct {
	manager *Manager
	current int64
	total   int64
}

func (progress *downloadProgress) Write(data []byte) (int, error) {
	progress.current += int64(len(data))
	progress.manager.reportProgress("fetch", "downloading", progress.current, progress.total)
	return len(data), nil
}

func validDigest(digest string) bool {
	if !strings.HasPrefix(digest, "sha256:") || len(digest) != len("sha256:")+64 {
		return false
	}
	_, err := hex.DecodeString(strings.TrimPrefix(digest, "sha256:"))
	return err == nil && digest == strings.ToLower(digest)
}

func validateReleaseURL(raw string) error {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme != "https" || parsed.User != nil || parsed.Port() != "" {
		return fmt.Errorf("release download URL must be HTTPS")
	}
	switch strings.ToLower(parsed.Hostname()) {
	case "github.com", "objects.githubusercontent.com", "release-assets.githubusercontent.com":
		return nil
	default:
		return fmt.Errorf("release download URL host is not approved")
	}
}

func validateRedirect(request *http.Request, _ []*http.Request) error {
	if request.URL.Hostname() == "api.github.com" && request.URL.Scheme == "https" && request.URL.Port() == "" {
		return nil
	}
	return validateReleaseURL(request.URL.String())
}
