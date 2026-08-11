package main

import (
	"bytes"
	"context"
	"image/png"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestProjectRootRejectsSymlinkedDoctor(t *testing.T) {
	root := t.TempDir()
	writeProjectFixture(t, root)
	target := filepath.Join(root, "doctor-target.sh")
	if err := os.WriteFile(target, []byte("#!/bin/sh\n"), 0o700); err != nil {
		t.Fatalf("write target: %v", err)
	}
	if err := os.Mkdir(filepath.Join(root, "scripts"), 0o700); err != nil {
		t.Fatalf("create scripts: %v", err)
	}
	if err := os.Symlink(target, filepath.Join(root, "scripts", "doctor.sh")); err != nil {
		t.Fatalf("create symlink: %v", err)
	}

	if _, err := projectRootFrom(root); err == nil {
		t.Fatal("expected symlinked Doctor to be rejected")
	}
}

func TestProjectRootRequiresCanonicalModule(t *testing.T) {
	root := t.TempDir()
	writeProjectFixture(t, root)
	if err := os.Mkdir(filepath.Join(root, "scripts"), 0o700); err != nil {
		t.Fatalf("create scripts: %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, "scripts", "doctor.sh"), []byte("#!/bin/sh\n"), 0o700); err != nil {
		t.Fatalf("write Doctor: %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.invalid/not-omyaipc\n"), 0o600); err != nil {
		t.Fatalf("write module: %v", err)
	}

	if _, err := projectRootFrom(root); err == nil {
		t.Fatal("expected foreign module to be rejected")
	}
}

func TestInstallerAssetsRequirePreviewAndExposeOnlyLifecycleBindings(t *testing.T) {
	index, err := fs.ReadFile(assets, "frontend/dist/index.html")
	if err != nil {
		t.Fatalf("read installer HTML: %v", err)
	}
	if !strings.Contains(string(index), `id="confirm-install" type="button" disabled`) {
		t.Fatal("installer does not require preview before confirmation")
	}
	if strings.Contains(string(index), `id="version"`) {
		t.Fatal("graphical installer exposes a version input instead of the latest selector")
	}
	if strings.Contains(string(index), "EXPLICIT APPROVAL REQUIRED") {
		t.Fatal("installer still renders the persistent approval badge")
	}
	if !strings.Contains(string(index), `id="confirmation-dialog"`) || !strings.Contains(string(index), `id="approve-confirmation"`) {
		t.Fatal("installer does not expose the final confirmation dialog")
	}
	if !strings.Contains(string(index), `id="choose-install-location"`) || !strings.Contains(string(index), `id="install-location"`) {
		t.Fatal("installer does not expose the installation directory selector")
	}
	for _, stage := range []string{"check", "preview", "copy", "verify", "activate"} {
		if !strings.Contains(string(index), `data-stage="`+stage+`"><span`) {
			t.Fatalf("left installation stages omit %s progress binding", stage)
		}
	}
	javascript, err := fs.ReadFile(assets, "frontend/dist/app.js")
	if err != nil {
		t.Fatalf("read installer JavaScript: %v", err)
	}
	if !strings.Contains(string(index), `id="confirmation-target"`) || !strings.Contains(string(javascript), `confirmationTarget.textContent = preview.managedTargets[0]`) {
		t.Fatal("final confirmation does not repeat the selected workspace target")
	}
	if !strings.Contains(string(javascript), `confirmationDialog.showModal()`) || !strings.Contains(string(javascript), `approveConfirmation.addEventListener("click", install)`) {
		t.Fatal("final dialog is not the installation approval surface")
	}
	if !strings.Contains(string(javascript), `stateInstalled: "完成"`) {
		t.Fatal("Chinese completed state is missing")
	}
	if !strings.Contains(string(javascript), `stateDifferent: "文件有变化"`) || !strings.Contains(string(javascript), `Installed, but some files differ from this installer`) || !strings.Contains(string(javascript), `已经装好了，但里面有些文件和这个安装包不一样`) {
		t.Fatal("installed-content difference state is not clear in both languages")
	}
	if !strings.Contains(string(javascript), `markInstalledWorkspace(result.workspace)`) || !strings.Contains(string(javascript), `await progressSequence`) {
		t.Fatal("installer does not visibly complete queued progress")
	}
	if !strings.Contains(string(javascript), `planInstallGo: "Install latest stable Go"`) || !strings.Contains(string(javascript), `markInstalledGo(result.goVersion)`) {
		t.Fatal("installer does not present and complete automatic Go bootstrap")
	}
	if !strings.Contains(string(javascript), `window.go.main.App.ChooseInstallDirectory(language)`) || !strings.Contains(string(javascript), `window.go.main.App.InstallTarget()`) || !strings.Contains(string(javascript), `window.go.main.App.InstallHome()`) || !strings.Contains(string(javascript), `selectedInstallTarget = target`) {
		t.Fatal("installer does not bind the selected directory to its workspace target")
	}
	if !strings.Contains(string(javascript), `showingDefaultInstallTarget ? defaultInstallHome : selectedInstallTarget`) || !strings.Contains(string(javascript), `showingDefaultInstallTarget = false`) {
		t.Fatal("installer does not use the resolved home directory only for its default target")
	}
	if !strings.Contains(string(index), `id="operation-panel"`) || !strings.Contains(string(javascript), `operationItem.textContent = operationItemText(event.item`) {
		t.Fatal("installer does not expose live payload-file progress")
	}
	if !strings.Contains(string(index), `data-i18n="installQueue"`) || !strings.Contains(string(index), `class="terminal-window"`) {
		t.Fatal("installer does not expose the per-component queue and backend log")
	}
	for _, binding := range []string{`check.indeterminate = entry.state === "active"`, `track.setAttribute("role", "progressbar")`, `updateInstallItem(component, itemPercent)`, `pushActivity(event, component, itemPercent)`} {
		if !strings.Contains(string(javascript), binding) {
			t.Fatalf("installer queue omits progress binding %q", binding)
		}
	}
	if !strings.Contains(string(javascript), `document.body.classList.add("preview-mode")`) || !strings.Contains(string(javascript), `document.body.classList.remove("preview-mode")`) {
		t.Fatal("install preview is not presented as an isolated page")
	}
	if !strings.Contains(string(index), `id="completion" class="panel completion" hidden`) || !strings.Contains(string(javascript), `showCompletionPage(result)`) || !strings.Contains(string(javascript), `document.body.classList.add("complete-mode")`) {
		t.Fatal("successful activation does not transition to an isolated completion page")
	}
	if !strings.Contains(string(index), `id="open-omyaipc"`) || !strings.Contains(string(javascript), `window.go.main.App.OpenOMyAIPC()`) {
		t.Fatal("completion page does not expose the Open OMyAIPC action")
	}
	if !strings.Contains(string(javascript), `completionNoModel: "Activation only created the launcher and application entry. No model was contacted or selected."`) || !strings.Contains(string(javascript), `completionNoModel: "激活只创建启动命令和应用入口，没有连接、选择或调用任何模型。"`) {
		t.Fatal("completion page does not explain that activation is model-free")
	}
	if !strings.Contains(string(index), `<div class="brand-line">`) || !strings.Contains(string(index), `<img class="brand-icon" src="./icon.png" alt="" />`) {
		t.Fatal("installer brand does not keep the icon and OMyAIPC title on one line")
	}
	styles, err := fs.ReadFile(assets, "frontend/dist/styles.css")
	if err != nil {
		t.Fatalf("read installer styles: %v", err)
	}
	if !strings.Contains(string(styles), ".brand-line {\n  display: flex;\n  align-items: center;") {
		t.Fatal("installer brand line does not align the icon and title")
	}
	if !strings.Contains(string(styles), ".brand-icon {\n  width: 46px;\n  height: 46px;\n  flex: 0 0 46px;\n  transform: translate3d(0, 3px, 0);") {
		t.Fatal("installer icon is not optically lowered alongside the title")
	}
	if strings.Contains(string(styles), "prefers-reduced-motion: reduce") {
		t.Fatal("installer background and progress motion must remain active")
	}
	for _, compositorRule := range []string{
		"backface-visibility: hidden;",
		"contain: strict;",
		"will-change: transform;",
		"transform: translate3d(0, calc(100vh + 144px), 0);",
	} {
		if !strings.Contains(string(styles), compositorRule) {
			t.Fatalf("scan light omits compositor rule %q", compositorRule)
		}
	}
	if !strings.Contains(string(styles), `grid-template-rows: repeat(5, minmax(clamp(84px, 10vh, 108px), 1fr));`) || strings.Contains(string(styles), ".step:last-child {\n  border-bottom: 0;") {
		t.Fatal("desktop installation steps are not five equal responsive boxes with an activation bottom line")
	}
	for _, previewPageRule := range []string{"body.preview-mode .requirements", "body.preview-mode .lower-grid", "body.preview-mode .install-location-panel", "grid-template-rows: minmax(0, 0.62fr) minmax(0, 1.25fr) minmax(0, 1.13fr);"} {
		if !strings.Contains(string(styles), previewPageRule) {
			t.Fatalf("isolated preview page omits style %q", previewPageRule)
		}
	}
	for _, completionPageRule := range []string{"body.complete-mode .requirements", "body.complete-mode .operation-panel", "body.complete-mode .completion", "grid-template-rows: minmax(0, 1fr) auto auto auto;"} {
		if !strings.Contains(string(styles), completionPageRule) {
			t.Fatalf("isolated completion page omits style %q", completionPageRule)
		}
	}
	for _, responsiveRule := range []string{"@media (min-width: 881px) and (max-height: 1600px)", "@media (max-width: 880px)", "@media (max-width: 680px)", "animation: item-scan 1.05s linear infinite;", "animation: overall-scan 1.2s linear infinite;"} {
		if !strings.Contains(string(styles), responsiveRule) {
			t.Fatalf("responsive installer queue omits style %q", responsiveRule)
		}
	}

	typeOfApp := reflect.TypeOf(&App{})
	want := []string{"CancelInstall", "Check", "ChooseInstallDirectory", "ConfirmInstall", "InstallHome", "InstallTarget", "OpenOMyAIPC", "PrepareInstall"}
	if got := exportedMethods(typeOfApp); !reflect.DeepEqual(got, want) {
		t.Fatalf("exported Wails bindings = %v, want %v", got, want)
	}
}

func TestLaunchDesktopEntryUsesGIOWithoutShell(t *testing.T) {
	root := t.TempDir()
	desktop := filepath.Join(root, "org.opentsc.OMyAIPC.desktop")
	if err := os.WriteFile(desktop, []byte("[Desktop Entry]\nType=Application\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	capture := filepath.Join(root, "capture")
	gio := filepath.Join(root, "gio")
	script := "#!/bin/sh\nprintf '%s\\n' \"$@\" > \"$CAPTURE\"\n"
	if err := os.WriteFile(gio, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", root)
	t.Setenv("CAPTURE", capture)
	if err := launchDesktopEntry(context.Background(), desktop); err != nil {
		t.Fatalf("launch desktop entry: %v", err)
	}
	output, err := os.ReadFile(capture)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := string(output), "launch\n"+desktop+"\n"; got != want {
		t.Fatalf("gio arguments = %q, want %q", got, want)
	}
}

func TestLaunchDesktopEntryRejectsSymlink(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "target.desktop")
	if err := os.WriteFile(target, []byte("[Desktop Entry]\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "entry.desktop")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	if err := launchDesktopEntry(context.Background(), link); err == nil {
		t.Fatal("symlinked desktop entry was accepted")
	}
}

func TestInstallerEmbedsPNGApplicationIcon(t *testing.T) {
	icon, err := fs.ReadFile(assets, "frontend/dist/icon.png")
	if err != nil {
		t.Fatalf("read installer icon: %v", err)
	}
	if len(icon) < 8 || !reflect.DeepEqual(icon[:8], []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a}) {
		t.Fatal("installer icon is not a PNG image")
	}
	if len(icon) < 100_000 {
		t.Fatal("installer PNG icon is unexpectedly small or truncated")
	}
	decoded, err := png.Decode(bytes.NewReader(icon))
	if err != nil {
		t.Fatalf("decode installer PNG icon: %v", err)
	}
	hasTransparent := false
	hasOpaque := false
	for y := decoded.Bounds().Min.Y; y < decoded.Bounds().Max.Y && (!hasTransparent || !hasOpaque); y++ {
		for x := decoded.Bounds().Min.X; x < decoded.Bounds().Max.X; x++ {
			_, _, _, alpha := decoded.At(x, y).RGBA()
			hasTransparent = hasTransparent || alpha == 0
			hasOpaque = hasOpaque || alpha == 0xffff
		}
	}
	if !hasTransparent || !hasOpaque {
		t.Fatal("installer PNG icon must contain transparent background and opaque artwork")
	}
}

func TestDoctorPathPrefersPackagedResources(t *testing.T) {
	root := t.TempDir()
	bin := filepath.Join(root, "omyaipc-installer")
	if err := os.WriteFile(bin, []byte("fixture"), 0o700); err != nil {
		t.Fatal(err)
	}
	doctor := filepath.Join(root, "resources", "scripts", "doctor.sh")
	if err := os.MkdirAll(filepath.Dir(doctor), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(doctor, []byte("#!/bin/sh\n"), 0o700); err != nil {
		t.Fatal(err)
	}

	got, err := doctorPathFrom(bin, t.TempDir())
	if err != nil {
		t.Fatalf("resolve packaged Doctor: %v", err)
	}
	if got != doctor {
		t.Fatalf("Doctor path = %q, want %q", got, doctor)
	}
}

func writeProjectFixture(t *testing.T, root string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(root, "PROJECT.md"), []byte("# fixture\n"), 0o600); err != nil {
		t.Fatalf("write PROJECT.md: %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module github.com/opentsc/omyaipc\n"), 0o600); err != nil {
		t.Fatalf("write go.mod: %v", err)
	}
}

func exportedMethods(value reflect.Type) []string {
	methods := make([]string, 0, value.NumMethod())
	for index := 0; index < value.NumMethod(); index++ {
		methods = append(methods, value.Method(index).Name)
	}
	return methods
}
