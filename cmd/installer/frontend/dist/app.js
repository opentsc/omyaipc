const rows = document.querySelector("#rows")
const status = document.querySelector("#status")
const refresh = document.querySelector("#refresh")
const prepare = document.querySelector("#prepare-install")
const previewPanel = document.querySelector("#preview")
const confirmInstall = document.querySelector("#confirm-install")
const cancelPreview = document.querySelector("#cancel-preview")
const previewBlocker = document.querySelector("#preview-blocker")
const activationState = document.querySelector("#activation-state")
const progressBar = document.querySelector("#progress-bar")
const languageToggle = document.querySelector("#language-toggle")
const confirmationDialog = document.querySelector("#confirmation-dialog")
const confirmationCommand = document.querySelector("#confirmation-command")
const confirmationTarget = document.querySelector("#confirmation-target")
const dismissConfirmation = document.querySelector("#dismiss-confirmation")
const approveConfirmation = document.querySelector("#approve-confirmation")
const requirementsPanel = document.querySelector(".requirements")
const operationPanel = document.querySelector("#operation-panel")
const operationPercent = document.querySelector("#operation-percent")
const operationStage = document.querySelector("#operation-stage")
const operationItem = document.querySelector("#operation-item")
const operationPlan = document.querySelector("#operation-plan")
const activityFeed = document.querySelector("#activity-feed")
const installLocation = document.querySelector("#install-location")
const chooseLocation = document.querySelector("#choose-install-location")
const completionPanel = document.querySelector("#completion")
const completionWorkspace = document.querySelector("#completion-workspace")
const openOMyAIPC = document.querySelector("#open-omyaipc")
const completionActionStatus = document.querySelector("#completion-action-status")
const closeInstaller = document.querySelector("#close-installer")

const messages = {
  en: {
    eyebrow: "LINUX BOOTSTRAP",
    title: "OMyAIPC INSTALLER",
    stepCheck: "CHECK",
    stepPreview: "PREVIEW",
    stepCopy: "INSTALL",
    stepVerify: "VERIFY",
    stepActivate: "ACTIVATE",
    systemRequirements: "SYSTEM & REQUIREMENTS",
    runCheck: "RUN CHECK",
    waitingCheck: "WAITING FOR SYSTEM CHECK",
    checkFailed: "CHECK FAILED",
    verification: "VERIFICATION",
    currentStage: "CURRENT STAGE",
    environmentFacts: "PUBLIC WORKSPACE PAYLOAD",
    doctorOnly: "DOCTOR OUTPUT ONLY",
    activation: "ACTIVATION",
    awaitingPreview: "AWAITING PREVIEW",
    installPreview: "INSTALL PREVIEW",
    exactCommand: "INSTALLATION ACTION",
    selector: "PAYLOAD SELECTOR",
    managedTargets: "MANAGED TARGETS",
    changes: "CHANGES",
    rollback: "ROLLBACK IMPLICATIONS",
    preconditions: "PRECONDITIONS",
    cancel: "CANCEL",
    confirmInstall: "CONFIRM INSTALL",
    initialStatus: "No machine state will be changed.",
    previewInstall: "PREVIEW INSTALL",
    installLocation: "INSTALL LOCATION",
    installLocationHint: "A new OMyAIPC folder will be created inside the directory you choose.",
    chooseLocation: "CHOOSE LOCATION",
    choosingLocation: "Choose a parent directory. The installer will create an OMyAIPC folder inside it.",
    locationSelected: "Installation location selected: {workspace}",
    locationUnchanged: "Installation location was not changed.",
    confirmationTitle: "CONFIRM INSTALLATION",
    confirmationCopy: "This will install the bundled OMyAIPC public workspace on this computer.",
    confirmationLocation: "INSTALL LOCATION",
    goBack: "GO BACK",
    installNow: "INSTALL",
    switchLanguage: "Switch to Chinese",
    readyConfirmation: "READY FOR CONFIRMATION",
    preconditionFailed: "PRECONDITION FAILED",
    confirmationRequired: "CONFIRMATION REQUIRED",
    installationBlocked: "INSTALLATION BLOCKED",
    previewInvalid: "PREVIEW INVALID",
    installationRunning: "INSTALLATION RUNNING",
    activationComplete: "ACTIVATION COMPLETE",
    completionKicker: "INSTALLATION COMPLETE",
    completionTitle: "OMyAIPC IS READY",
    completionCopy: "The workspace was installed and verified successfully.",
    completionWorkspaceLabel: "WORKSPACE",
    completionLauncherLabel: "HOW TO OPEN",
    completionLauncher: "Click Open OMyAIPC below, or use the application menu.",
    openOMyAIPC: "OPEN OMyAIPC",
    openingOMyAIPC: "Opening OMyAIPC...",
    openedOMyAIPC: "OMyAIPC opened.",
    completionNoModel: "Activation only created the launcher and application entry. No model was contacted or selected.",
    closeInstaller: "CLOSE INSTALLER",
    installationFailed: "INSTALLATION FAILED",
    installComplete: "OMyAIPC installation complete. Workspace: {workspace}",
    collectingFacts: "Collecting local facts...",
    checkComplete: "Check complete: {state}. Review the install plan before confirming.",
    inspectingPreconditions: "Inspecting installation preconditions...",
    confirmInstruction: "Read all six fields, then confirm this exact install.",
    blockedInstruction: "Installation cannot proceed until the reported precondition is resolved.",
    safetyGateRunning: "The safety gate is running before workspace staging...",
    copying: "Copying verified OMyAIPC workspace: {percent}%",
    installingComponent: "Installing {component}: {percent}%",
    checkingSafety: "Checking OMyAIPC installation preconditions...",
    verifyingWorkspace: "Verifying the installed public workspace...",
    activatingWorkspace: "Creating the OMyAIPC launcher and application entry...",
    previewCancelled: "Preview cancelled. No machine state was changed.",
    deployingWorkspace: "DEPLOYING OMyAIPC",
    currentOperation: "CURRENT OPERATION",
    installQueue: "INSTALL QUEUE",
    liveActivity: "BACKGROUND LOG",
    taskGo: "Go toolchain",
    taskOpenCode: "OpenCode CLI",
    taskWorkspace: "OMyAIPC workspace",
    queueWaiting: "Waiting",
    queueInstalling: "Installing latest stable release",
    queueReusing: "Using the version already on this computer",
    queueBundled: "Bundled payload · no download",
    queueRunning: "Running",
    queueComplete: "Complete",
    queueFailed: "Stopped",
    stageChecking: "CHECKING THIS COMPUTER",
    stageCopying: "INSTALLING SELECTED COMPONENTS",
    stageVerifying: "VERIFYING INSTALLATION",
    stageActivating: "ACTIVATING OMyAIPC",
    stageReady: "OMyAIPC READY",
    stageFailed: "INSTALLATION STOPPED",
    planBundled: "Bundled payload · no download",
    planOpenCode: "Reuse existing OpenCode",
    planInstallOpenCode: "Install latest OpenCode",
    planGo: "Reuse existing Go",
    planInstallGo: "Install latest stable Go",
    planMissing: "Prerequisite unavailable",
    blockedPrefix: "BLOCKED",
    rowSystem: "System",
    rowKernel: "Kernel",
    rowGraphics: "Graphics",
    rowNetwork: "GitHub connection",
    rowOpenCode: "OpenCode",
    rowGo: "Go",
    rowOMyAIPC: "OMyAIPC",
    stateInstalled: "INSTALLED",
    stateMissing: "MISSING",
    stateWarning: "WARNING",
    stateDifferent: "DIFFERENT",
    stateInfo: "INFO",
    snapshotOk: "OK",
    snapshotWarning: "WARNING",
  },
  zh: {
    eyebrow: "LINUX 引导安装",
    title: "OMyAIPC 安装器",
    stepCheck: "检查",
    stepPreview: "预览",
    stepCopy: "安装",
    stepVerify: "验证",
    stepActivate: "激活",
    systemRequirements: "系统与要求",
    runCheck: "运行检查",
    waitingCheck: "等待系统检查",
    checkFailed: "检查失败",
    verification: "验证",
    currentStage: "当前阶段",
    environmentFacts: "公开工作区载荷",
    doctorOnly: "仅显示 DOCTOR 输出",
    activation: "激活",
    awaitingPreview: "等待预览",
    installPreview: "安装预览",
    exactCommand: "安装操作",
    selector: "载荷选择",
    managedTargets: "受管目标",
    changes: "变更内容",
    rollback: "回滚影响",
    preconditions: "前置条件",
    cancel: "取消",
    confirmInstall: "确认安装",
    initialStatus: "不会更改任何本机状态。",
    previewInstall: "预览安装",
    installLocation: "安装位置",
    installLocationHint: "选择父目录后，安装器会在其中新建 OMyAIPC 文件夹。",
    chooseLocation: "选择位置",
    choosingLocation: "请选择父目录，安装器会在其中创建 OMyAIPC 文件夹。",
    locationSelected: "已选择安装位置：{workspace}",
    locationUnchanged: "安装位置未更改。",
    confirmationTitle: "确认安装",
    confirmationCopy: "即将在这台电脑上安装随安装器提供的 OMyAIPC 公开工作区。",
    confirmationLocation: "安装位置",
    goBack: "返回",
    installNow: "安装",
    switchLanguage: "切换到英文",
    readyConfirmation: "可以确认",
    preconditionFailed: "前置条件未通过",
    confirmationRequired: "需要确认",
    installationBlocked: "安装已阻止",
    previewInvalid: "预览无效",
    installationRunning: "正在安装",
    activationComplete: "激活完成",
    completionKicker: "安装完成",
    completionTitle: "OMyAIPC 已准备就绪",
    completionCopy: "工作区已经安装并通过完整性验证。",
    completionWorkspaceLabel: "工作区",
    completionLauncherLabel: "如何打开",
    completionLauncher: "点击下方的“打开 OMyAIPC”，也可以从应用菜单启动。",
    openOMyAIPC: "打开 OMyAIPC",
    openingOMyAIPC: "正在打开 OMyAIPC...",
    openedOMyAIPC: "OMyAIPC 已打开。",
    completionNoModel: "激活只创建启动命令和应用入口，没有连接、选择或调用任何模型。",
    closeInstaller: "关闭安装器",
    installationFailed: "安装失败",
    installComplete: "OMyAIPC 安装完成。工作区：{workspace}",
    collectingFacts: "正在收集本机信息...",
    checkComplete: "检查完成：{state}。确认前请查看安装方案。",
    inspectingPreconditions: "正在检查安装前置条件...",
    confirmInstruction: "请阅读全部六项内容，然后确认本次安装。",
    blockedInstruction: "解决报告的前置条件后才能继续安装。",
    safetyGateRunning: "正在运行安全门禁，之后才会暂存工作区...",
    copying: "正在复制已验证的 OMyAIPC 工作区：{percent}%",
    installingComponent: "正在安装 {component}：{percent}%",
    checkingSafety: "正在检查 OMyAIPC 安装前置条件...",
    verifyingWorkspace: "正在验证已安装的公开工作区...",
    activatingWorkspace: "正在创建 OMyAIPC 启动器和应用入口...",
    previewCancelled: "预览已取消，未更改任何本机状态。",
    deployingWorkspace: "正在部署 OMyAIPC",
    currentOperation: "当前操作",
    installQueue: "安装项目",
    liveActivity: "后台执行日志",
    taskGo: "Go 工具链",
    taskOpenCode: "OpenCode CLI",
    taskWorkspace: "OMyAIPC 工作区",
    queueWaiting: "等待安装",
    queueInstalling: "安装最新版稳定版本",
    queueReusing: "使用这台电脑上的现有版本",
    queueBundled: "内置载荷 · 无需下载",
    queueRunning: "正在执行",
    queueComplete: "已完成",
    queueFailed: "已停止",
    stageChecking: "正在检查这台电脑",
    stageCopying: "正在安装所选内容",
    stageVerifying: "正在验证安装内容",
    stageActivating: "正在激活 OMyAIPC",
    stageReady: "OMyAIPC 已就绪",
    stageFailed: "安装已停止",
    planBundled: "内置载荷 · 无需下载",
    planOpenCode: "复用现有 OpenCode",
    planInstallOpenCode: "安装最新版 OpenCode",
    planGo: "复用现有 Go",
    planInstallGo: "安装最新版稳定 Go",
    planMissing: "前置依赖不可用",
    blockedPrefix: "已阻止",
    rowSystem: "系统",
    rowKernel: "内核",
    rowGraphics: "图形设备",
    rowNetwork: "GitHub 连接",
    rowOpenCode: "OpenCode",
    rowGo: "Go",
    rowOMyAIPC: "OMyAIPC",
    stateInstalled: "完成",
    stateMissing: "缺失",
    stateWarning: "警告",
    stateDifferent: "文件有变化",
    stateInfo: "信息",
    snapshotOk: "正常",
    snapshotWarning: "警告",
  },
}

const previewTextZH = {
  "Install the bundled OMyAIPC public workspace": "安装内置的 OMyAIPC 公开工作区",
  "Install missing command-line tools and the bundled OMyAIPC public workspace": "安装缺少的命令行工具和内置的 OMyAIPC 公开工作区",
  "resolve the latest stable Go toolchain at execution time from go.dev": "执行时从 go.dev 获取最新版稳定 Go 工具链",
  "verify the official Go archive size and SHA-256 checksum before activating it for this user": "核对官方 Go 压缩包大小和 SHA-256 后，再为当前用户激活",
  "go.dev is reachable for the Go toolchain download": "可以连接 go.dev 下载 Go 工具链",
  "no Go command, activation link, or residual managed Go toolchain exists": "不存在 Go 命令、激活链接或残留的安装器 Go 工具链",
  "the existing Go command remains available and unchanged": "继续使用现有 Go，且不作修改",
  "the existing OpenCode CLI remains available and unchanged": "继续使用现有 OpenCode CLI，且不作修改",
  "The installer never replaces an existing target. If a verified command-line tool finishes installing but the workspace later fails, that tool remains available for a safe retry; the installer does not delete it automatically.": "安装器绝不替换已有目标。如果命令行工具已经安装成功，但工作区随后安装失败，该工具会保留供安全重试；安装器不会自动删除它。",
  "Install the latest OpenCode CLI and the bundled OMyAIPC public workspace": "安装最新版 OpenCode CLI 和内置的 OMyAIPC 公开工作区",
  "OpenCode latest + bundled payload": "OpenCode 最新版 + 内置载荷",
  "resolve the latest OpenCode CLI release at execution time from the approved GitHub release source": "执行时从获准的 GitHub Release 来源解析最新版 OpenCode CLI",
  "verify the OpenCode archive size and SHA-256 digest, extract one executable, and run --version in isolation": "核对 OpenCode 压缩包大小和 SHA-256，提取唯一可执行文件并隔离运行 --version",
  "activate the verified OpenCode CLI without replacing any existing OpenCode command": "激活已验证的 OpenCode CLI，不替换任何已有 OpenCode 命令",
  "verify every file in the bundled public OMyAIPC payload against its SHA-256 manifest": "根据 SHA-256 清单验证随安装器提供的 OMyAIPC 公开载荷中的每个文件",
  "create an OMyAIPC folder in the selected installation directory and copy the clean Mode B workspace into it": "在所选安装目录中创建 OMyAIPC 文件夹，并将干净的 Mode B 工作区复制进去",
  "create the omyaipc launcher that opens the installed workspace in OpenCode": "创建 omyaipc 启动器，通过 OpenCode 打开已安装的工作区",
  "create the OMyAIPC application-menu entry": "创建 OMyAIPC 应用菜单入口",
  "The installer never replaces an existing target. If activation is interrupted after a target is committed, the new residual remains visible and blocks retry until the user chooses how to remove it.": "安装器绝不替换已有目标。如果激活在某个目标提交后中断，新产生的残留会保留并阻止重试，直到用户自行决定如何移除。",
  "The installer never replaces an existing target. If OpenCode finishes installing but the workspace later fails, the verified managed OpenCode remains available for a safe retry; the installer does not delete it automatically.": "安装器绝不替换已有目标。如果 OpenCode 已安装完成但工作区随后失败，已验证的受管 OpenCode 会保留供安全重试；安装器不会自动删除它。",
  "Linux amd64 with glibc": "使用 glibc 的 Linux amd64 系统",
  "non-root user": "非 root 用户",
  "OpenCode CLI is available as the workspace host": "OpenCode CLI 可作为工作区宿主使用",
  "GitHub is reachable for the OpenCode release download": "可以连接 GitHub 以下载 OpenCode Release",
  "OpenCode Desktop is absent and no OpenCode process is active": "未安装 OpenCode Desktop，且没有正在运行的 OpenCode 进程",
  "no foreign OpenCode activation or residual managed OpenCode state exists": "不存在外部 OpenCode 激活入口或残留的受管 OpenCode 状态",
  "Go is available for OMyAIPC deterministic commands": "Go 可供 OMyAIPC 确定性命令使用",
  "the bundled public payload and SHA-256 manifest are valid": "随安装器提供的公开载荷和 SHA-256 清单有效",
  "the selected parent directory exists as a writable real directory": "所选父目录存在、可写且是真实目录",
  "the OMyAIPC workspace, launcher, and desktop entry do not already exist": "OMyAIPC 工作区、启动器和桌面入口尚不存在",
  "Resolve the reported precondition, then create a new preview.": "解决报告的前置条件，然后创建新预览。",
  "Wait for the other OMyAIPC installation to finish, then create a new preview.": "等待其他 OMyAIPC 安装完成，然后创建新预览。",
  "Install OpenCode or make its command available, then create a new preview.": "请先安装 OpenCode 或确保其命令可用，然后创建新预览。",
  "Install the required Go toolchain, then create a new preview.": "请先安装所需的 Go 工具链，然后创建新预览。",
  "Keep the existing OMyAIPC installation, or remove it yourself before creating a new preview. The installer will not overwrite it.": "请保留已有 OMyAIPC 安装，或自行移除后再创建新预览。安装器不会覆盖它。",
}

const icons = {
  system: "▱",
  kernel: "◇",
  graphics: "▦",
  network: "↗",
  opencode: "□",
  go: "⌘",
  omyaipc: "◆",
}

let approvalHandle = ""
let installing = false
let previewGeneration = 0
let lastSnapshot = null
let lastPreview = null
let rowsMessageKey = "waitingCheck"
let statusState = { key: "initialStatus", values: null, raw: "" }
let activationKey = "awaitingPreview"
let previewStateKey = ""
let progressSequence = Promise.resolve()
let lastProgressKey = ""
let currentProgressEvent = null
let activityEvents = []
let installItems = []
let activeInstallItem = ""
let lastActivityKey = ""
let progressRevision = 0
let operationTerminal = null
let completionActionState = { key: "", raw: "" }
let selectedInstallTarget = ""
let defaultInstallHome = ""
let showingDefaultInstallTarget = true
let language = navigator.language.toLowerCase().startsWith("zh") ? "zh" : "en"
try {
  const savedLanguage = localStorage.getItem("omyaipc-installer-language")
  if (savedLanguage === "en" || savedLanguage === "zh") language = savedLanguage
} catch (_) {
  // Language persistence is optional; the installer works without storage.
}

function t(key, values = {}) {
  const template = messages[language][key] || messages.en[key] || key
  return template.replace(/\{(\w+)\}/g, (_, name) => values[name] ?? "")
}

function setStatus(key, values = {}) {
  statusState = { key, values, raw: "" }
  status.textContent = t(key, values)
}

function setRawStatus(value) {
  statusState = { key: "", values: null, raw: String(value) }
  status.textContent = statusState.raw
}

function setActivation(key) {
  activationKey = key
  activationState.textContent = t(key)
}

function setPreviewState(key) {
  previewStateKey = key
  document.querySelector("#preview-state").textContent = key ? t(key) : ""
}

function renderInstallTarget() {
  installLocation.textContent = selectedInstallTarget ? (showingDefaultInstallTarget ? defaultInstallHome : selectedInstallTarget) : "—"
  installLocation.title = selectedInstallTarget
}

function rowIcon(id) {
  if (id.startsWith("gpu-")) return icons.graphics
  return icons[id] || "·"
}

function rowLabel(id) {
  if (id.startsWith("gpu-")) return t("rowGraphics")
  const keys = {
    system: "rowSystem",
    kernel: "rowKernel",
    graphics: "rowGraphics",
    network: "rowNetwork",
    opencode: "rowOpenCode",
    go: "rowGo",
    omyaipc: "rowOMyAIPC",
  }
  return t(keys[id] || id)
}

function rowDetail(item) {
  if (language !== "zh") return item.detail
  if (item.detail === "CPU only") return "仅使用 CPU"
  if (item.detail === "OpenCode CLI") return "OpenCode 命令行工具"
  if (item.detail === "Installed workspace") return "工作区已安装"
  if (item.detail === "Not installed") return "尚未安装"
  if (item.detail === "Partial installation") return "安装不完整"
  if (item.detail === "Installed, but some files differ from this installer") return "已经装好了，但里面有些文件和这个安装包不一样"
  if (item.detail.startsWith("GitHub (")) return `GitHub${item.detail.slice(6)}`
  return item.detail
}

function renderRows(snapshot) {
  rowsMessageKey = ""
  rows.replaceChildren(...snapshot.rows.map((item) => {
    const row = document.createElement("div")
    row.className = "requirement-row"

    const icon = document.createElement("span")
    icon.className = "row-icon"
    icon.textContent = rowIcon(item.id)

    const copy = document.createElement("div")
    copy.className = "row-copy"
    const label = document.createElement("span")
    label.textContent = rowLabel(item.id)
    const detail = document.createElement("strong")
    detail.textContent = rowDetail(item)
    copy.append(label, detail)

    const state = document.createElement("span")
    state.className = `state state-${item.state}`
    state.textContent = t(`state${item.state.charAt(0).toUpperCase()}${item.state.slice(1)}`)

    const mark = document.createElement("i")
    row.append(icon, copy, state, mark)
    return row
  }))
}

function render(snapshot) {
  lastSnapshot = snapshot
  renderRows(snapshot)
  initializeInstallItems()
  renderOperationPlan()
  const state = t(snapshot.status === "warning" ? "snapshotWarning" : "snapshotOk")
  setStatus("checkComplete", { state })
  prepare.disabled = false
}

function snapshotState(id) {
  return lastSnapshot?.rows.find((row) => row.id === id)?.state || "missing"
}

function initializeInstallItems() {
  installItems = [
    {
      id: "go",
      labelKey: "taskGo",
      mode: snapshotState("go") === "installed" ? "reuse" : "install",
      state: snapshotState("go") === "installed" ? "done" : "queued",
      percent: snapshotState("go") === "installed" ? 100 : 0,
    },
    {
      id: "opencode",
      labelKey: "taskOpenCode",
      mode: snapshotState("opencode") === "installed" ? "reuse" : "install",
      state: snapshotState("opencode") === "installed" ? "done" : "queued",
      percent: snapshotState("opencode") === "installed" ? 100 : 0,
    },
    {
      id: "workspace",
      labelKey: "taskWorkspace",
      mode: "bundled",
      state: "queued",
      percent: 0,
    },
  ]
  activeInstallItem = ""
}

function installItemDetail(item) {
  if (item.state === "failed") return t("queueFailed")
  if (item.state === "active") return t("queueRunning")
  if (item.state === "done") {
    return item.mode === "reuse" ? t("queueReusing") : t("queueComplete")
  }
  if (item.mode === "reuse") return t("queueReusing")
  if (item.mode === "bundled") return t("queueBundled")
  return t("queueInstalling")
}

function renderOperationPlan() {
  if (!installItems.length) initializeInstallItems()
  operationPlan.replaceChildren(...installItems.map((entry) => {
    const item = document.createElement("div")
    item.className = `install-item ${entry.state}`
    item.dataset.component = entry.id

    const check = document.createElement("input")
    check.className = "install-item-check"
    check.type = "checkbox"
    check.disabled = true
    check.checked = entry.state === "done"
    check.indeterminate = entry.state === "active"
    check.setAttribute("aria-label", `${t(entry.labelKey)}: ${installItemDetail(entry)}`)

    const copy = document.createElement("div")
    copy.className = "install-item-copy"
    const label = document.createElement("strong")
    label.textContent = t(entry.labelKey)
    const detail = document.createElement("span")
    detail.className = "operation-item-status"
    detail.textContent = installItemDetail(entry)
    copy.append(label, detail)

    const track = document.createElement("div")
    track.className = "item-progress-track"
    track.setAttribute("role", "progressbar")
    track.setAttribute("aria-valuemin", "0")
    track.setAttribute("aria-valuemax", "100")
    track.setAttribute("aria-valuenow", String(entry.percent))
    const fill = document.createElement("span")
    fill.className = "item-progress-fill"
    fill.style.width = `${entry.percent}%`
    track.append(fill)

    const percent = document.createElement("span")
    percent.className = "install-item-percent"
    percent.textContent = `${entry.percent}%`
    item.append(check, copy, track, percent)
    return item
  }))
}

function operationItemText(item) {
  if (language !== "zh") return item
  const translations = {
    "Linux, OpenCode, Go, and managed targets": "Linux、OpenCode、Go 和受管目标",
    "Checking Go toolchain installation targets": "正在检查 Go 工具链安装位置",
    "Downloading the latest Go toolchain": "正在下载最新版稳定 Go 工具链",
    "Verifying the downloaded Go toolchain": "正在验证下载的 Go 工具链",
    "Activating the verified Go toolchain": "正在激活已验证的 Go 工具链",
    "Checking OpenCode CLI installation targets": "正在检查 OpenCode CLI 安装位置",
    "Checking workspace targets after tool activation": "正在检查工具激活后的工作区目标",
    "OpenCode safety and managed targets": "OpenCode 安全门禁和受管目标",
    "Preparing OpenCode CLI": "正在准备 OpenCode CLI",
    "Downloading the latest OpenCode CLI": "正在下载最新版 OpenCode CLI",
    "Verifying the downloaded OpenCode CLI": "正在验证下载的 OpenCode CLI",
    "Activating the verified OpenCode CLI": "正在激活已验证的 OpenCode CLI",
    "Workspace preconditions after OpenCode activation": "OpenCode 激活后的工作区前置条件",
    "Installation preconditions passed": "安装前置条件已通过",
    "Bundled public workspace": "内置公开工作区",
    "Workspace files copied": "工作区文件复制完成",
    "Installed workspace SHA-256 and file modes": "已安装工作区的 SHA-256 和文件权限",
    "Installed workspace verified": "已安装工作区验证完成",
    "OMyAIPC launcher and application entry": "OMyAIPC 启动器和应用入口",
    "OMyAIPC is ready": "OMyAIPC 已就绪",
  }
  return translations[item] || item
}

function stageHeading(stage) {
  const keys = {
    check: "stageChecking",
    copy: "stageCopying",
    verify: "stageVerifying",
    activate: "stageActivating",
  }
  return t(keys[stage] || "stageChecking")
}

function plannedToolInstall(id) {
  return installItems.find((item) => item.id === id)?.mode === "install"
}

function workspaceGlobalStart() {
  const missing = Number(plannedToolInstall("go")) + Number(plannedToolInstall("opencode"))
  if (missing === 2) return 60
  if (missing === 1) return 55
  return 0
}

function overallPercent(event) {
  if (event.stage === "check") return event.status === "complete" ? 12 : 4
  if (event.stage === "copy") {
    if (plannedToolInstall("go") || plannedToolInstall("opencode")) {
      return Math.max(0, Math.min(70, Math.round(event.current)))
    }
    const ratio = event.total > 0 ? event.current / event.total : 0
    return Math.round(12 + Math.min(1, ratio) * 58)
  }
  if (event.stage === "verify") return event.status === "complete" ? 86 : 78
  if (event.stage === "activate") return event.status === "complete" ? 100 : 92
  return 0
}

function componentForEvent(event) {
  const item = event.item || ""
  if (item.includes("Go toolchain")) return "go"
  if (item.includes("OpenCode CLI")) return "opencode"
  if (event.stage === "check") {
    return installItems.find((entry) => entry.state === "queued")?.id || "workspace"
  }
  return "workspace"
}

function componentPercent(event, component) {
  if (component === "workspace") {
    if (event.stage === "check") return event.status === "complete" ? 8 : 3
    if (event.stage === "verify") return event.status === "complete" ? 90 : 82
    if (event.stage === "activate") return event.status === "complete" ? 100 : 94
    const start = workspaceGlobalStart()
    if (start > 0 && event.total === 100) {
      return Math.max(8, Math.min(72, Math.round(8 + ((event.current - start) / Math.max(1, 70 - start)) * 64)))
    }
    const ratio = event.total > 0 ? event.current / event.total : 0
    return Math.max(8, Math.min(72, Math.round(8 + ratio * 64)))
  }

  const bothMissing = plannedToolInstall("go") && plannedToolInstall("opencode")
  let start = 0
  let end = 55
  if (bothMissing) {
    start = component === "go" ? 0 : 30
    end = component === "go" ? 30 : 60
  }
  return Math.max(1, Math.min(100, Math.round(((event.current - start) / Math.max(1, end - start)) * 100)))
}

function updateInstallItem(component, percent, failed = false) {
  if (activeInstallItem && activeInstallItem !== component) {
    const previous = installItems.find((entry) => entry.id === activeInstallItem)
    if (previous && previous.state === "active") {
      previous.state = "done"
      previous.percent = 100
    }
  }
  const item = installItems.find((entry) => entry.id === component)
  if (!item) return
  activeInstallItem = failed ? "" : component
  item.state = failed ? "failed" : (percent >= 100 ? "done" : "active")
  item.percent = Math.max(item.percent, Math.min(100, percent))
  if (item.state === "done") activeInstallItem = ""
  renderOperationPlan()
}

function pushActivity(event, component, percent) {
  const item = event.item || event.stage
  const bucket = Math.floor(percent / 10)
  const key = `${event.stage}:${component}:${item}:${bucket}`
  if (key === lastActivityKey) return
  lastActivityKey = key
  const now = new Date()
  activityEvents.push({
    time: now.toLocaleTimeString([], { hour12: false, hour: "2-digit", minute: "2-digit", second: "2-digit" }),
    stage: event.stage,
    item,
    percent,
  })
  if (activityEvents.length > 12) activityEvents.shift()
}

function renderActivityFeed() {
  activityFeed.replaceChildren(...activityEvents.map((event) => {
    const item = document.createElement("li")
    const time = document.createElement("time")
    time.textContent = event.time
    const message = document.createElement("span")
    const stage = t(`step${event.stage.charAt(0).toUpperCase()}${event.stage.slice(1)}`)
    message.textContent = `${stage} · ${operationItemText(event.item)} · ${event.percent}%`
    item.append(time, message)
    return item
  }))
  activityFeed.scrollTop = activityFeed.scrollHeight
}

function showOperationPage() {
  document.body.classList.remove("preview-mode")
  document.body.classList.remove("complete-mode")
  completionPanel.hidden = true
  requirementsPanel.hidden = true
  operationPanel.hidden = false
  operationPanel.classList.remove("entering")
  void operationPanel.offsetWidth
  operationPanel.classList.add("entering")
  operationPercent.textContent = "0%"
  operationStage.textContent = t("stageChecking")
  operationItem.textContent = operationItemText("Bundled public workspace")
  activityEvents = []
  lastActivityKey = ""
  currentProgressEvent = null
  operationTerminal = null
  progressRevision = 0
  initializeInstallItems()
  operationPanel.classList.remove("failed")
  document.querySelectorAll(".step.failed").forEach((node) => node.classList.remove("failed"))
  renderActivityFeed()
  renderOperationPlan()
  setWorkflowStage("copy")
  operationPanel.scrollIntoView({ behavior: "smooth", block: "start" })
}
function setCompletionAction(key = "", raw = "") {
  completionActionState = { key, raw }
  completionActionStatus.textContent = raw || (key ? t(key) : "")
}

function showCompletionPage(result) {
  document.body.classList.remove("preview-mode")
  document.body.classList.add("complete-mode")
  completionWorkspace.textContent = result.workspace
  completionPanel.hidden = false
  setCompletionAction()
  setWorkflowStage("activate", "complete")
  completionPanel.scrollIntoView({ behavior: "smooth", block: "start" })
}

function showRowsMessage(key) {
  rowsMessageKey = key
  const message = document.createElement("div")
  message.className = key === "checkFailed" ? "loading error" : "loading"
  message.textContent = t(key)
  rows.replaceChildren(message)
}

async function check() {
  refresh.disabled = true
  setStatus("collectingFacts")
  try {
    const snapshot = await window.go.main.App.Check()
    render(snapshot)
  } catch (error) {
    lastSnapshot = null
    showRowsMessage("checkFailed")
    setRawStatus(error)
  } finally {
    refresh.disabled = false
  }
}

function fillList(selector, values) {
  const list = document.querySelector(selector)
  list.replaceChildren(...values.map((value) => {
    const item = document.createElement("li")
    item.textContent = language === "zh" ? previewTextZH[value] || value : value
    return item
  }))
}

function translateBlocker(value) {
  if (language !== "zh" || !value) return value
  const [message, recovery = ""] = value.split(" Recovery: ")
  const translatedMessage = message
    .replace("safety blocked: ", "安全门禁阻止：")
    .replace("OpenCode CLI is required to open the installed workspace", "需要 OpenCode CLI 才能打开已安装的工作区")
    .replace("Go is required by the installed OMyAIPC workspace", "已安装的 OMyAIPC 工作区需要 Go")
    .replace("another OMyAIPC install is active", "另一个 OMyAIPC 安装正在运行")
    .replace("OMyAIPC workspace already exists", "OMyAIPC 工作区已存在")
    .replace("OMyAIPC launcher already exists", "OMyAIPC 启动器已存在")
    .replace("OMyAIPC desktop entry already exists", "OMyAIPC 桌面入口已存在")
    .replace("selected installation directory is not writable", "所选安装目录不可写")
  return recovery ? `${translatedMessage} 恢复方法：${previewTextZH[recovery] || recovery}` : translatedMessage
}

function renderPreviewContent(preview) {
  const exactCommand = language === "zh" ? previewTextZH[preview.exactCommand] || preview.exactCommand : preview.exactCommand
  document.querySelector("#preview-command").textContent = exactCommand
  confirmationCommand.textContent = exactCommand
  confirmationTarget.textContent = preview.managedTargets[0] || ""
  document.querySelector("#preview-selector").textContent = language === "zh" ? previewTextZH[preview.selector] || preview.selector : preview.selector
  document.querySelector("#preview-rollback").textContent = language === "zh" ? previewTextZH[preview.rollback] || preview.rollback : preview.rollback
  fillList("#preview-targets", preview.managedTargets)
  fillList("#preview-changes", preview.changes)
  fillList("#preview-preconditions", preview.preconditions)
  previewBlocker.hidden = !preview.blocked
  previewBlocker.textContent = preview.blocked ? `${t("blockedPrefix")}: ${translateBlocker(preview.blocked)}` : ""
}

function renderPreview(preview) {
  lastPreview = preview
  document.body.classList.remove("complete-mode")
  completionPanel.hidden = true
  document.body.classList.add("preview-mode")
  approvalHandle = preview.confirmationToken || ""
  renderPreviewContent(preview)
  setPreviewState(preview.canConfirm ? "readyConfirmation" : "preconditionFailed")
  confirmInstall.disabled = !preview.canConfirm
  cancelPreview.disabled = false
  previewPanel.hidden = false
  setActivation(preview.canConfirm ? "confirmationRequired" : "installationBlocked")
  setWorkflowStage("preview")
  previewPanel.scrollIntoView({ behavior: "smooth", block: "nearest" })
}

async function prepareInstall() {
  const generation = ++previewGeneration
  const previousApproval = approvalHandle
  approvalHandle = ""
  confirmInstall.disabled = true
  if (previousApproval) await window.go.main.App.CancelInstall(previousApproval)
  prepare.disabled = true
  setStatus("inspectingPreconditions")
  setWorkflowStage("preview")
  try {
    const preview = await window.go.main.App.PrepareInstall()
    if (generation !== previewGeneration) {
      if (preview.confirmationToken) await window.go.main.App.CancelInstall(preview.confirmationToken)
      return
    }
    renderPreview(preview)
    setStatus(preview.canConfirm ? "confirmInstruction" : "blockedInstruction")
  } catch (error) {
    if (generation !== previewGeneration) return
    approvalHandle = ""
    confirmInstall.disabled = true
    setPreviewState("previewInvalid")
    setRawStatus(error)
  } finally {
    if (!installing) prepare.disabled = false
  }
}

async function chooseInstallDirectory() {
  if (installing) return
  const previous = selectedInstallTarget
  chooseLocation.disabled = true
  prepare.disabled = true
  confirmInstall.disabled = true
  setStatus("choosingLocation")
  try {
    const target = await window.go.main.App.ChooseInstallDirectory(language)
    if (!target || target === previous) {
      confirmInstall.disabled = !approvalHandle
      setStatus("locationUnchanged")
      return
    }
    selectedInstallTarget = target
    showingDefaultInstallTarget = false
    renderInstallTarget()
    previewGeneration++
    approvalHandle = ""
    lastPreview = null
    confirmationDialog.close()
    previewPanel.hidden = true
    setPreviewState("")
    setActivation("awaitingPreview")
    setWorkflowStage("preview")
    setStatus("locationSelected", { workspace: target })
  } catch (error) {
    confirmInstall.disabled = !approvalHandle
    setRawStatus(error)
  } finally {
    chooseLocation.disabled = false
    if (!installing) prepare.disabled = false
  }
}

async function install() {
  if (!approvalHandle || installing) return
  const approval = approvalHandle
  approvalHandle = ""
  installing = true
  previewGeneration++
  confirmInstall.disabled = true
  cancelPreview.disabled = true
  prepare.disabled = true
  refresh.disabled = true
  chooseLocation.disabled = true
  confirmationDialog.close()
  previewPanel.hidden = true
  progressSequence = Promise.resolve()
  lastProgressKey = ""
  progressBar.style.width = "0"
  showOperationPage()
  setActivation("installationRunning")
  setStatus("safetyGateRunning")
  try {
    const result = await window.go.main.App.ConfirmInstall(approval)
    await waitForProgressIdle()
    operationTerminal = { state: "complete", workspace: result.workspace }
    setActivation("activationComplete")
    markInstalledWorkspace(result.workspace)
    if (result.installedOpenCode) markInstalledOpenCode(result.openCodeVersion)
    if (result.installedGo) markInstalledGo(result.goVersion)
    setStatus("installComplete", { workspace: result.workspace })
    progressBar.style.width = "100%"
    operationPercent.textContent = "100%"
    installItems.forEach((item) => { item.state = "done"; item.percent = 100 })
    activeInstallItem = ""
    renderOperationPlan()
    operationStage.textContent = t("stageReady")
    operationItem.textContent = result.workspace
    showCompletionPage(result)
  } catch (error) {
    await waitForProgressIdle()
    operationTerminal = { state: "failed", error: String(error) }
    setActivation("installationFailed")
    setRawStatus(error)
    operationPanel.classList.add("failed")
    if (activeInstallItem) updateInstallItem(activeInstallItem, installItems.find((item) => item.id === activeInstallItem)?.percent || 0, true)
    operationStage.textContent = t("stageFailed")
    operationItem.textContent = String(error)
    let failedStep = document.querySelector(".step.active")
    if (!failedStep) {
      const order = ["check", "preview", "copy", "verify", "activate"]
      const progressStage = currentProgressEvent?.stage === "check" ? "copy" : (currentProgressEvent?.stage || "copy")
      const currentIndex = order.indexOf(progressStage)
      const failedStage = currentProgressEvent?.status === "complete" ? order[Math.min(order.length - 1, currentIndex + 1)] : progressStage
      failedStep = document.querySelector(`.step[data-stage="${failedStage}"]`)
    }
    if (failedStep) {
      failedStep.classList.remove("active")
      failedStep.classList.add("failed")
    }
  } finally {
    installing = false
    refresh.disabled = false
    prepare.disabled = false
    chooseLocation.disabled = operationTerminal?.state === "complete"
  }
}

async function waitForProgressIdle() {
  let stableChecks = 0
  while (stableChecks < 2) {
    const revision = progressRevision
    await new Promise((resolve) => setTimeout(resolve, 100))
    await progressSequence
    if (revision === progressRevision) stableChecks++
    else stableChecks = 0
  }
}

function setWorkflowStage(stage, status = "running") {
  const order = ["check", "preview", "copy", "verify", "activate"]
  const currentIndex = order.indexOf(stage)
  document.querySelectorAll("[data-stage]").forEach((node) => {
    const index = order.indexOf(node.dataset.stage)
    const done = index < currentIndex || (index === currentIndex && status === "complete")
    const active = index === currentIndex && status !== "complete"
    node.classList.toggle("done", done)
    if (node.classList.contains("step")) {
      node.classList.toggle("active", active)
    } else {
      node.classList.toggle("on", active)
    }
  })
}

function renderProgress(event) {
  const railStage = event.stage === "check" ? "copy" : event.stage
  setWorkflowStage(railStage, event.status)
  currentProgressEvent = event
  const percent = overallPercent(event)
  const component = componentForEvent(event)
  const itemPercent = componentPercent(event, component)
  progressBar.style.width = `${percent}%`
  operationPercent.textContent = `${percent}%`
  operationStage.textContent = stageHeading(event.stage)
  operationItem.textContent = operationItemText(event.item || event.stage)
  updateInstallItem(component, itemPercent)
  pushActivity(event, component, itemPercent)
  renderActivityFeed()
  if (event.stage === "copy" && event.total > 0) {
    if (component === "workspace") {
      setStatus("copying", { percent })
    } else {
      const componentName = t(installItems.find((item) => item.id === component)?.labelKey || component)
      setStatus("installingComponent", { component: componentName, percent: itemPercent })
    }
  } else {
    const labels = {
      check: "checkingSafety",
      verify: "verifyingWorkspace",
      activate: "activatingWorkspace",
    }
    if (labels[event.stage]) setStatus(labels[event.stage])
  }
}

function handleProgress(event) {
  if (operationTerminal) return
  const component = componentForEvent(event)
  const percent = componentPercent(event, component)
  progressRevision++
  let key = `${event.stage}:${event.status}:${event.item || ""}`
  if (event.stage === "copy" && event.total > 0) {
    const isToolDownload = (event.item || "").startsWith("Downloading the latest")
    key += isToolDownload ? `:${Math.floor(percent)}` : `:${event.current}`
  }
  if (key === lastProgressKey) return
  lastProgressKey = key
  progressSequence = progressSequence.then(async () => {
    renderProgress(event)
    const visibleWorkspaceFile = event.stage === "copy" && component === "workspace" && event.status === "running"
    await new Promise((resolve) => setTimeout(resolve, visibleWorkspaceFile ? 24 : 16))
  })
}
function markInstalledWorkspace(workspace) {
  if (!lastSnapshot) return
  const item = lastSnapshot.rows.find((row) => row.id === "omyaipc")
  if (!item) return
  item.state = "installed"
  item.detail = "Installed workspace"
  renderRows(lastSnapshot)
}

function markInstalledOpenCode(version) {
  if (!lastSnapshot) return
  const item = lastSnapshot.rows.find((row) => row.id === "opencode")
  if (!item) return
  item.state = "installed"
  item.detail = version ? `OpenCode CLI ${version}` : "OpenCode CLI"
  renderRows(lastSnapshot)
  renderOperationPlan()
}
function markInstalledGo(version) {
  if (!lastSnapshot) return
  const item = lastSnapshot.rows.find((row) => row.id === "go")
  if (!item) return
  item.state = "installed"
  item.detail = version || "Go toolchain"
  renderRows(lastSnapshot)
  renderOperationPlan()
}


function applyLanguage() {
  document.documentElement.lang = language === "zh" ? "zh-CN" : "en"
  completionActionStatus.textContent = completionActionState.raw || (completionActionState.key ? t(completionActionState.key) : "")
  document.querySelectorAll("[data-i18n]").forEach((node) => {
    node.textContent = t(node.dataset.i18n)
  })
  document.querySelector(".steps").setAttribute("aria-label", language === "zh" ? "安装步骤" : "Installation steps")
  languageToggle.textContent = language === "zh" ? "EN" : "中文"
  languageToggle.setAttribute("aria-label", t("switchLanguage"))
  if (lastSnapshot) renderRows(lastSnapshot)
  else if (rowsMessageKey) showRowsMessage(rowsMessageKey)
  if (lastPreview) renderPreviewContent(lastPreview)
  renderOperationPlan()
  if (operationTerminal?.state === "complete") {
    operationStage.textContent = t("stageReady")
    operationItem.textContent = operationTerminal.workspace
  } else if (operationTerminal?.state === "failed") {
    operationStage.textContent = t("stageFailed")
    operationItem.textContent = operationTerminal.error
  } else if (currentProgressEvent) {
    operationStage.textContent = stageHeading(currentProgressEvent.stage)
    operationItem.textContent = operationItemText(currentProgressEvent.item || currentProgressEvent.stage)
  }
  renderActivityFeed()
  if (previewStateKey) setPreviewState(previewStateKey)
  setActivation(activationKey)
  status.textContent = statusState.raw || t(statusState.key, statusState.values || {})
}

languageToggle.addEventListener("click", () => {
  language = language === "en" ? "zh" : "en"
  try {
    localStorage.setItem("omyaipc-installer-language", language)
  } catch (_) {
    // Persistence is optional.
  }
  applyLanguage()
})
refresh.addEventListener("click", check)
chooseLocation.addEventListener("click", chooseInstallDirectory)
prepare.addEventListener("click", prepareInstall)
confirmInstall.addEventListener("click", () => {
  if (approvalHandle && !installing) confirmationDialog.showModal()
})
dismissConfirmation.addEventListener("click", () => confirmationDialog.close())
approveConfirmation.addEventListener("click", install)
cancelPreview.addEventListener("click", async () => {
  if (installing) return
  previewGeneration++
  const approval = approvalHandle
  approvalHandle = ""
  if (approval) await window.go.main.App.CancelInstall(approval)
  lastPreview = null
  document.body.classList.remove("preview-mode")
  confirmationDialog.close()
  previewPanel.hidden = true
  confirmInstall.disabled = true
  setPreviewState("")
  setActivation("awaitingPreview")
  setWorkflowStage("preview")
  setStatus("previewCancelled")
})
openOMyAIPC.addEventListener("click", async () => {
  openOMyAIPC.disabled = true
  setCompletionAction("openingOMyAIPC")
  try {
    await window.go.main.App.OpenOMyAIPC()
    setCompletionAction("openedOMyAIPC")
  } catch (error) {
    setCompletionAction("", String(error))
  } finally {
    openOMyAIPC.disabled = false
  }
})
closeInstaller.addEventListener("click", () => {
  if (window.runtime?.Quit) {
    window.runtime.Quit()
    return
  }
  window.close()
})
if (window.runtime?.EventsOn) {
  window.runtime.EventsOn("installer:progress", handleProgress)
}
applyLanguage()
window.addEventListener("DOMContentLoaded", async () => {
  try {
    ;[selectedInstallTarget, defaultInstallHome] = await Promise.all([
      window.go.main.App.InstallTarget(),
      window.go.main.App.InstallHome(),
    ])
    renderInstallTarget()
  } catch (error) {
    setRawStatus(error)
  }
  await check()
})
