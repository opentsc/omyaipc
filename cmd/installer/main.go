package main

import (
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/opentsc/omyaipc/internal/gotoolchain"
	installerstate "github.com/opentsc/omyaipc/internal/installer"
	"github.com/opentsc/omyaipc/internal/opencode"
	"github.com/opentsc/omyaipc/internal/workspace"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	linuxoptions "github.com/wailsapp/wails/v2/pkg/options/linux"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	if runtime.GOOS != "linux" {
		fmt.Fprintln(os.Stderr, "installer: Linux is required")
		os.Exit(1)
	}
	doctor, err := doctorPath()
	if err != nil {
		fmt.Fprintln(os.Stderr, "installer:", err)
		os.Exit(1)
	}
	payload, manifest, err := payloadPaths()
	if err != nil {
		fmt.Fprintln(os.Stderr, "installer:", err)
		os.Exit(1)
	}
	desktopProxy, hasDesktopProxy := detectDesktopProxy()
	var proxyEnvironment []string
	if hasDesktopProxy {
		proxyEnvironment = desktopProxy.environment()
	}
	var app *App
	emitProgress := func(progress workspace.Progress) {
		if app != nil {
			app.emitProgress(progress)
		}
	}
	manager, err := workspace.New(workspace.Config{PayloadRoot: payload, ManifestPath: manifest})
	if err != nil {
		fmt.Fprintln(os.Stderr, "installer:", err)
		os.Exit(1)
	}
	openCodeConfig := opencode.Config{}
	if hasDesktopProxy {
		openCodeConfig.Proxy = desktopProxy.proxy
	}
	openCodeManager, err := opencode.New(openCodeConfig)
	if err != nil {
		fmt.Fprintln(os.Stderr, "installer:", err)
		os.Exit(1)
	}
	goConfig := gotoolchain.Config{}
	if hasDesktopProxy {
		goConfig.Proxy = desktopProxy.proxy
	}
	goManager, err := gotoolchain.New(goConfig)
	if err != nil {
		fmt.Fprintln(os.Stderr, "installer:", err)
		os.Exit(1)
	}
	workspaceLifecycle := installerstate.NewWorkspaceLifecycle(manager)
	app = NewApp(
		installerstate.NewService(doctor, proxyEnvironment...),
		installerstate.NewController(installerstate.NewBootstrapLifecycle(workspaceLifecycle, openCodeManager, goManager, emitProgress), nil),
		manager,
	)
	icon, err := assets.ReadFile("frontend/dist/icon.png")
	if err != nil {
		fmt.Fprintln(os.Stderr, "installer: read window icon:", err)
		os.Exit(1)
	}
	if err := wails.Run(&options.App{
		Title:     "OMyAIPC Installer",
		Width:     1180,
		Height:    720,
		MinWidth:  960,
		MinHeight: 620,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 248, G: 248, B: 246, A: 1},
		Linux: &linuxoptions.Options{
			Icon:             icon,
			ProgramName:      "omyaipc-installer",
			WebviewGpuPolicy: linuxoptions.WebviewGpuPolicyNever,
		},
		OnStartup: app.startup,
		Bind:      []interface{}{app},
	}); err != nil {
		fmt.Fprintln(os.Stderr, "installer:", err)
		os.Exit(1)
	}
}

func payloadPaths() (string, string, error) {
	executable, err := os.Executable()
	if err != nil {
		return "", "", fmt.Errorf("resolve executable: %w", err)
	}
	resolved, err := filepath.EvalSymlinks(executable)
	if err != nil {
		return "", "", fmt.Errorf("resolve executable links: %w", err)
	}
	resources := filepath.Join(filepath.Dir(resolved), "resources")
	payload := filepath.Join(resources, "payload")
	manifest := filepath.Join(resources, "payload-manifest.sha256")
	payloadInfo, payloadErr := os.Lstat(payload)
	manifestInfo, manifestErr := os.Lstat(manifest)
	if payloadErr != nil || !payloadInfo.IsDir() || payloadInfo.Mode()&os.ModeSymlink != 0 {
		return "", "", fmt.Errorf("bundled OMyAIPC payload is unavailable")
	}
	if manifestErr != nil || !manifestInfo.Mode().IsRegular() || manifestInfo.Mode()&os.ModeSymlink != 0 {
		return "", "", fmt.Errorf("bundled OMyAIPC manifest is unavailable")
	}
	return payload, manifest, nil
}

func projectRoot() (string, error) {
	directory, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("resolve working directory: %w", err)
	}
	return projectRootFrom(directory)
}

func doctorPath() (string, error) {
	executable, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("resolve executable: %w", err)
	}
	directory, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("resolve working directory: %w", err)
	}
	return doctorPathFrom(executable, directory)
}

func doctorPathFrom(executable, directory string) (string, error) {
	resolvedExecutable, err := filepath.EvalSymlinks(executable)
	if err == nil {
		packaged := filepath.Join(filepath.Dir(resolvedExecutable), "resources", "scripts", "doctor.sh")
		if validExecutableFile(packaged) {
			return packaged, nil
		}
	}
	root, err := projectRootFrom(directory)
	if err != nil {
		return "", fmt.Errorf("locate packaged resources or checkout: %w", err)
	}
	return filepath.Join(root, "scripts", "doctor.sh"), nil
}

func projectRootFrom(directory string) (string, error) {
	directory, err := filepath.Abs(directory)
	if err != nil {
		return "", fmt.Errorf("resolve project root: %w", err)
	}
	for {
		if canonicalProjectRoot(directory) {
			return directory, nil
		}
		parent := filepath.Dir(directory)
		if parent == directory {
			return "", fmt.Errorf("run from an OMyAIPC checkout")
		}
		directory = parent
	}
}

func canonicalProjectRoot(directory string) bool {
	if !validExecutableFile(filepath.Join(directory, "scripts", "doctor.sh")) {
		return false
	}
	project, err := os.Lstat(filepath.Join(directory, "PROJECT.md"))
	if err != nil || !project.Mode().IsRegular() || project.Mode()&os.ModeSymlink != 0 {
		return false
	}
	modulePath := filepath.Join(directory, "go.mod")
	module, err := os.Lstat(modulePath)
	if err != nil || !module.Mode().IsRegular() || module.Mode()&os.ModeSymlink != 0 {
		return false
	}
	content, err := os.ReadFile(modulePath)
	if err != nil {
		return false
	}
	return strings.HasPrefix(string(content), "module github.com/opentsc/omyaipc\n")
}

func validExecutableFile(path string) bool {
	info, err := os.Lstat(path)
	return err == nil && info.Mode().IsRegular() && info.Mode()&os.ModeSymlink == 0 && info.Mode()&0o111 != 0
}
