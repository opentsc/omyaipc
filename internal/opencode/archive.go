package opencode

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func extractArchive(archivePath, destination string) (string, error) {
	archiveFile, err := os.Open(archivePath)
	if err != nil {
		return "", fmt.Errorf("open archive: %w", err)
	}
	defer archiveFile.Close()
	gzipReader, err := gzip.NewReader(archiveFile)
	if err != nil {
		return "", fmt.Errorf("open gzip stream: %w", err)
	}
	defer gzipReader.Close()
	tarReader := tar.NewReader(gzipReader)
	binaryPath := filepath.Join(destination, managedTool)
	found := false
	for {
		header, err := tarReader.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", fmt.Errorf("read tar entry: %w", err)
		}
		if found || header.Name != managedTool {
			return "", fmt.Errorf("archive must contain exactly one root opencode file")
		}
		if header.Typeflag != tar.TypeReg && header.Typeflag != 0 {
			return "", fmt.Errorf("archive opencode entry must be a regular file")
		}
		if header.Size <= 0 || header.Size > maxArchiveBytes || header.Mode&0o111 == 0 || header.Mode&0o6000 != 0 {
			return "", fmt.Errorf("archive opencode entry has unsafe mode or size")
		}
		output, err := os.OpenFile(binaryPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, os.FileMode(header.Mode)&0o777)
		if err != nil {
			return "", fmt.Errorf("create staged opencode: %w", err)
		}
		_, copyErr := io.CopyN(output, tarReader, header.Size)
		syncErr := output.Sync()
		closeErr := output.Close()
		if copyErr != nil {
			return "", fmt.Errorf("extract staged opencode: %w", copyErr)
		}
		if syncErr != nil {
			return "", fmt.Errorf("sync staged opencode: %w", syncErr)
		}
		if closeErr != nil {
			return "", fmt.Errorf("close staged opencode: %w", closeErr)
		}
		found = true
	}
	if !found {
		return "", fmt.Errorf("archive has no root opencode file")
	}
	return binaryPath, nil
}

func verifyBinary(ctx context.Context, path, expected string) (string, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() || info.Mode()&0o111 == 0 || info.Mode()&os.ModeSetuid != 0 || info.Mode()&os.ModeSetgid != 0 {
		return "", fmt.Errorf("binary is not a regular executable")
	}
	verifyRoot, err := os.MkdirTemp("", "omyaipc-verify-")
	if err != nil {
		return "", fmt.Errorf("create isolated verification home: %w", err)
	}
	defer os.RemoveAll(verifyRoot)
	for _, name := range []string{"config", "data", "state", "cache", "opencode-config"} {
		if err := os.Mkdir(filepath.Join(verifyRoot, name), 0o700); err != nil {
			return "", fmt.Errorf("create isolated verification directory: %w", err)
		}
	}
	command := exec.CommandContext(ctx, path, "--version")
	command.Dir = verifyRoot
	command.Env = []string{
		"HOME=" + verifyRoot,
		"PATH=/usr/bin:/bin",
		"XDG_CONFIG_HOME=" + filepath.Join(verifyRoot, "config"),
		"XDG_DATA_HOME=" + filepath.Join(verifyRoot, "data"),
		"XDG_STATE_HOME=" + filepath.Join(verifyRoot, "state"),
		"XDG_CACHE_HOME=" + filepath.Join(verifyRoot, "cache"),
		"OPENCODE_CONFIG_DIR=" + filepath.Join(verifyRoot, "opencode-config"),
	}
	var output cappedBuffer
	command.Stdout = &output
	command.Stderr = io.Discard
	if err := command.Run(); err != nil {
		return "", fmt.Errorf("run --version: %w", err)
	}
	version, err := normalizeVersion(strings.TrimSpace(output.String()))
	if err != nil {
		return "", fmt.Errorf("binary reported invalid version: %w", err)
	}
	if expected != "" && version != expected {
		return "", fmt.Errorf("binary reported %q, want %q", version, expected)
	}
	return version, nil
}

type cappedBuffer struct {
	bytes.Buffer
}

func (buffer *cappedBuffer) Write(data []byte) (int, error) {
	if buffer.Len()+len(data) > 4096 {
		return 0, fmt.Errorf("version output exceeds limit")
	}
	return buffer.Buffer.Write(data)
}
