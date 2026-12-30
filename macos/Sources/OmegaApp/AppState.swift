import AppKit
import Foundation
import OmegaKit
import SwiftUI

struct ModelReview: Decodable {
    struct Finding: Decodable {
        let action: String
        let votes: [String]
        let ticket: String?
        let command: String?
    }
    let requested: Int
    let failed: [String]?
    let findings: [Finding]
}

@MainActor
final class AppState: ObservableObject {
    @Published var nav: NavItem = .home
    @Published var info: Info?
    @Published var messages: [SessionMessage] = []
    @Published var sessionRunning = false
    @Published var reviewing = false
    @Published var reviewers = ""
    @Published var review: ModelReview?
    @Published var reviewStatus = ""
    @Published var sessionIdle = false
    @Published var sessionStatus = ""
    @Published var sessionStats: SessionStats?
    @Published var sessionInfo = SessionInfo()
    @Published var answeredIDs: Set<Int> = []
    @Published var errorText: String?
    @Published var toastText: String?
    @Published var dryRun = false
    @Published var prompt = ""
    @Published var settings: AppSettings?
    @Published var models: [ModelChoice] = []
    @Published var customModel = ""
    @Published var steps: [StepInfo] = []
    @Published var routinesInfo: RoutinesInfo?
    @Published var selectedRoutineName = ""
    @Published var check: Check?
    @Published var checkBusy = false
    @Published var notes = ""
    @Published var tools: [ToolInfo] = []
    @Published var toolOutput = ""
    @Published var toolRunning = false
    @Published var runs: [RunInfo] = []
    @Published var runText = ""
    @Published var selectedRun: String?
    @Published var ready = false
    @Published var homeAsk = ""
    @Published var toolArg = ""
    @Published var selectedTool: String?
    @Published var passwordDraft = ""
    @Published var choicePicks: Set<String> = []
    @Published var skillsView: SkillsViewData?
    @Published var selectedSkillName: String?
    @Published var skillInstallSource = ""
    @Published var skillBusy = false
    @Published var configure: ConfigureReport?
    @Published var configureBusy = false
    @Published var agentsView: AgentsViewData?
    @Published var agentsIdleMinutes = 120
    @Published var actionOutput = ""
    @Published var providers: [ProviderStatus] = []
    @Published var selectedProvider = ""
    @Published var setupKey = ""
    @Published var setupBaseURL = ""
    @Published var setupNotes: [String] = []
    @Published var setupBusy = false
    @Published var providerReady = false
    @Published var monitor = MonitorSnap()

    // DiskTree scanner state
    @Published var diskFolder = ""
    @Published var diskAll = false
    @Published var diskDryRun = false
    @Published var diskBusy = false
    @Published var diskReport: DiskTreeReport?
    @Published var diskSelectedPaths: Set<String> = []
    @Published var diskMoveResults: [DiskTreeMoveResult] = []

    // Sidebar live badge counts
    @Published var configurePendingCount = 0
    @Published var agentsLeftoverCount = 0

    // View UI state (kept in AppState so builds work with both Xcode and CommandLineTools)
    @Published var historySearch = ""
    @Published var toolsSearch = ""
    @Published var stepSearch = ""
    @Published var confirmRemoveSkill: String?
    @Published var confirmEndAll = false
    @Published var confirmTrash = false
    @Published var confirmClearNotes = false
    @Published var showAdvancedURL = false
    @Published var collapsedToolRowIDs: Set<String> = []
    @Published var newRoutineName = ""
    @Published var draftStepIDs: [String] = []
    @Published var draftStopOnFail: Set<String> = []
    @Published var draftOnlyBelowGB: Double = 0
    @Published var draftDays: Set<String> = []
    @Published var routineDirty = false

    func loadRoutineDraft() {
        guard let r = routinesInfo?.routines.first(where: { $0.name == selectedRoutineName }) else {
            return
        }
        draftStepIDs = r.steps.map(\.id)
        draftStopOnFail = Set(r.stop_on_fail)
        draftOnlyBelowGB = r.only_below_free_gb
        draftDays = Set(r.days)
        routineDirty = false
    }

    private var bridge: Bridge?
    private var monitorTask: Task<Void, Never>?
    private var toastTask: Task<Void, Never>?

    var t: (String) -> String {
        { key in self.info?.text[key] ?? key }
    }

    func t(_ key: String, fallback: String) -> String {
        if let v = info?.text[key], !v.isEmpty { return v }
        return fallback
    }

    func showToast(_ message: String) {
        toastText = message
        toastTask?.cancel()
        toastTask = Task {
            try? await Task.sleep(nanoseconds: 2_600_000_000)
            if !Task.isCancelled {
                toastText = nil
            }
        }
    }

    func copyToClipboard(_ text: String) {
        NSPasteboard.general.clearContents()
        NSPasteboard.general.setString(text, forType: .string)
        showToast(t("gui.copied", fallback: "Copied"))
    }

    func revealInFinder(_ path: String) {
        let expanded = (path as NSString).expandingTildeInPath
        let url = URL(fileURLWithPath: expanded)
        NSWorkspace.shared.activateFileViewerSelecting([url])
    }

    func pickFolder(initial: String) -> String? {
        let panel = NSOpenPanel()
        panel.canChooseFiles = false
        panel.canChooseDirectories = true
        panel.allowsMultipleSelection = false
        if !initial.isEmpty {
            let expanded = (initial as NSString).expandingTildeInPath
            panel.directoryURL = URL(fileURLWithPath: expanded)
        }
        return panel.runModal() == .OK ? panel.url?.path : nil
    }

    func start(bridgeURL: URL, demo: Bool) {
        guard bridge == nil else { return }
        do {
            let b = try Bridge(bridgeURL: bridgeURL, demo: demo)
            b.onEvent = { [weak self] name, data in
                guard name == "omega" else { return }
                Task { @MainActor [weak self] in
                    self?.handleEvent(data)
                }
            }
            bridge = b
            Task {
                await refreshInfo()
                await refreshBadges()
            }
            startMonitorPolling()
        } catch {
            errorText = error.localizedDescription
        }
    }

    func stop() {
        monitorTask?.cancel()
        monitorTask = nil
        bridge?.stop()
        bridge = nil
    }

    func startMonitorPolling() {
        monitorTask?.cancel()
        monitorTask = Task { [weak self] in
            while !Task.isCancelled {
                await self?.refreshMonitor()
                try? await Task.sleep(nanoseconds: 60_000_000_000)
            }
        }
    }

    func refreshMonitor() async {
        guard let bridge else { return }
        if let dto: MonitorDTO = try? await bridge.call("Monitor") {
            monitor = MonitorSnap(dto)
        }
    }

    func refreshBadges() async {
        guard let bridge else { return }
        if let cfg: ConfigureReport = try? await bridge.call("Configure") {
            configure = cfg
            let diskPending = cfg.disk.filter { !$0.ok }.count
            let toolPending = cfg.tools.filter(\.installed).reduce(0) { $0 + ($1.pending ?? 0) }
            configurePendingCount = diskPending + toolPending
        }
        if let ag: AgentsViewData = try? await bridge.call("Agents") {
            agentsView = ag
            agentsLeftoverCount = ag.count ?? 0
        }
    }

    func refreshCurrentView() async {
        await refreshInfo()
        await refreshMonitor()
        switch nav {
        case .home: await refreshBadges()
        case .session: break
        case .history: await loadHistory()
        case .tools: await loadTools()
        case .skills: await loadSkills()
        case .configure: await loadConfigure()
        case .agents: await loadAgents()
        case .system: await loadSystem()
        case .settings: await loadSettings()
        }
    }

    func refreshInfo() async {
        guard let bridge else { return }
        do {
            let i: Info = try await bridge.call("Info")
            info = i
            ready = true
            providerReady = i.ready || i.demo
            errorText = nil
            if !providerReady && nav == .home {
                nav = .settings
            }
        } catch {
            errorText = error.localizedDescription
        }
    }

    var canStart: Bool {
        !sessionRunning && !reviewing && providerReady
    }

    func runReview(ticket: String? = nil) async {
        guard let bridge, !reviewing, !sessionRunning, info?.demo == false else { return }
        guard ticket == nil || !dryRun else { return }
        let specs = reviewers.split(separator: ",").map { $0.trimmingCharacters(in: .whitespacesAndNewlines) }
        reviewing = true
        review = nil
        reviewStatus = ""
        defer { reviewing = false }
        do {
            if let ticket {
                reviewStatus = try await bridge.call("ApplyReviewed", [ticket])
            } else {
                review = try await bridge.call("CompareModels", [specs, dryRun])
            }
        } catch {
            reviewStatus = error.localizedDescription
        }
    }

    func startTask(_ task: String, prompt: String = "") async {
        guard let bridge, !reviewing else { return }
        review = nil
        do {
            messages = []
            answeredIDs = []
            sessionStats = nil
            sessionIdle = false
            sessionStatus = t("gui.working", fallback: "Working…")
            nav = .session
            let info: SessionInfo = try await bridge.call("Start", [task, prompt, dryRun])
            sessionInfo = info
            sessionRunning = true
            errorText = nil
        } catch {
            errorText = error.localizedDescription
            sessionRunning = false
        }
    }

    func newSession() {
        guard !sessionRunning else { return }
        messages = []
        answeredIDs = []
        sessionStats = nil
        sessionStatus = ""
        sessionInfo = SessionInfo()
        nav = .home
    }

    func sendReply() async {
        guard let bridge, !prompt.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty else { return }
        let text = prompt
        prompt = ""
        sessionIdle = false
        sessionStatus = t("gui.working", fallback: "Working…")
        do {
            try await bridge.callVoid("Send", [text])
        } catch {
            errorText = error.localizedDescription
        }
    }

    func confirm(id: Int, decision: String) async {
        guard let bridge else { return }
        answeredIDs.insert(id)
        do { try await bridge.callVoid("Confirm", [id, decision]) }
        catch { errorText = error.localizedDescription }
    }

    func choose(id: Int, picks: [String]) async {
        guard let bridge else { return }
        answeredIDs.insert(id)
        do { try await bridge.callVoid("Choose", [id, picks]) }
        catch { errorText = error.localizedDescription }
    }

    func password(id: Int, secret: String) async {
        guard let bridge else { return }
        answeredIDs.insert(id)
        do { try await bridge.callVoid("Password", [id, secret]) }
        catch { errorText = error.localizedDescription }
    }

    func stopSession() async {
        guard let bridge else { return }
        do { try await bridge.callVoid("Stop") }
        catch { errorText = error.localizedDescription }
    }

    func forceQuitSession() {
        Task {
            if let bridge {
                try? await bridge.callVoid("Shutdown")
            }
            stop()
            NSApplication.shared.terminate(nil)
        }
    }

    func setMode(_ mode: String) async {
        guard let bridge else { return }
        do {
            let m: String = try await bridge.call("SetMode", [mode])
            sessionInfo.mode = m
        } catch {
            errorText = error.localizedDescription
        }
    }

    func loadSettings() async {
        guard let bridge else { return }
        do {
            settings = try await bridge.call("Settings")
            await loadProviders()
            await loadModels()
        } catch {
            errorText = error.localizedDescription
        }
    }

    func loadModels() async {
        guard let bridge else { return }
        if let list: [ModelChoice] = try? await bridge.call("Models") {
            models = list
        }
    }

    func setModel(_ choice: String) async {
        guard let bridge else { return }
        do {
            try await bridge.callVoid("SetModel", [choice])
            settings = try await bridge.call("Settings")
            showToast(t("gui.saved", fallback: "Saved"))
        } catch {
            errorText = error.localizedDescription
        }
    }

    func loadProviders() async {
        guard let bridge else { return }
        do {
            let list: [ProviderStatus] = try await bridge.call("Providers")
            providers = list
            if selectedProvider.isEmpty {
                selectedProvider = list.first(where: \.current)?.name ?? list.first?.name ?? ""
            }
            if let p = list.first(where: { $0.name == selectedProvider }) {
                setupBaseURL = p.baseURL ?? p.defaultURL ?? ""
            }
        } catch {
            errorText = error.localizedDescription
        }
    }

    func selectProvider(_ name: String) {
        selectedProvider = name
        if let p = providers.first(where: { $0.name == name }) {
            setupBaseURL = p.baseURL ?? p.defaultURL ?? ""
            setupKey = ""
            setupNotes = []
        }
    }

    func saveSetup() async {
        guard let bridge, !selectedProvider.isEmpty else { return }
        setupBusy = true
        defer { setupBusy = false }
        do {
            let r: SetupResult = try await bridge.call("SaveSetup", [selectedProvider, setupKey, setupBaseURL])
            setupNotes = r.notes ?? []
            setupKey = ""
            await refreshInfo()
            await loadProviders()
            await loadSettings()
            showToast(t("gui.saved", fallback: "Saved"))
            errorText = nil
        } catch {
            errorText = error.localizedDescription
        }
    }

    func setSetting(key: String, value: String) async {
        guard let bridge else { return }
        do {
            try await bridge.callVoid("SetSetting", [key, value])
            await refreshInfo()
            settings = try await bridge.call("Settings")
            showToast(t("gui.saved", fallback: "Saved"))
        } catch {
            errorText = error.localizedDescription
        }
    }

    func loadSystem() async {
        guard let bridge else { return }
        do {
            steps = try await bridge.call("Steps")
            notes = try await bridge.call("Notes")
            routinesInfo = try await bridge.call("Routines")
            if selectedRoutineName.isEmpty {
                selectedRoutineName = routinesInfo?.default ?? routinesInfo?.routines.first?.name ?? ""
            }
            if check == nil {
                await runCheck()
            }
        } catch {
            errorText = error.localizedDescription
        }
    }

    func runCheck() async {
        guard let bridge else { return }
        checkBusy = true
        defer { checkBusy = false }
        do {
            check = try await bridge.call("Check")
        } catch {
            errorText = error.localizedDescription
        }
    }

    func clearNotes() async {
        guard let bridge else { return }
        do {
            try await bridge.callVoid("ClearNotes")
            notes = ""
            showToast(t("gui.system.notes_clear", fallback: "Notes cleared"))
        } catch {
            errorText = error.localizedDescription
        }
    }

    func skipStep(id: String, skip: Bool) async {
        guard let bridge else { return }
        do {
            try await bridge.callVoid("SkipStep", [id, skip])
            steps = try await bridge.call("Steps")
        } catch {
            errorText = error.localizedDescription
        }
    }

    func scanDiskTree() async {
        guard let bridge else { return }
        diskBusy = true
        diskMoveResults = []
        diskSelectedPaths = []
        defer { diskBusy = false }
        do {
            diskReport = try await bridge.call("DiskTree", [diskFolder, 2, 40, diskAll])
        } catch {
            errorText = error.localizedDescription
        }
    }

    func trashSelectedDiskPaths() async {
        guard let bridge, !diskSelectedPaths.isEmpty else { return }
        diskBusy = true
        defer { diskBusy = false }
        do {
            let paths = Array(diskSelectedPaths).sorted()
            diskMoveResults = try await bridge.call("DiskTreeTrash", [paths, diskDryRun])
            diskSelectedPaths = []
            if !diskDryRun {
                diskReport = try await bridge.call("DiskTree", [diskFolder, 2, 40, diskAll])
                await refreshMonitor()
            }
        } catch {
            errorText = error.localizedDescription
        }
    }

    func saveRoutine(name: String, ids: [String], stopOnFail: [String], onlyBelowGB: Double, days: [String]) async {
        guard let bridge else { return }
        do {
            try await bridge.callVoid("SaveRoutine", [name, ids, stopOnFail, onlyBelowGB, days])
            routinesInfo = try await bridge.call("Routines")
            selectedRoutineName = name
            showToast(t("gui.saved", fallback: "Saved"))
        } catch {
            errorText = error.localizedDescription
        }
    }

    func loadTools() async {
        guard let bridge else { return }
        do {
            tools = try await bridge.call("Tools")
            if selectedTool == nil {
                selectedTool = tools.first?.id
            }
        } catch {
            errorText = error.localizedDescription
        }
    }

    func runTool(id: String, arg: String) async {
        guard let bridge else { return }
        toolRunning = true
        toolOutput = ""
        defer { toolRunning = false }
        do {
            let out: String = try await bridge.call("RunTool", [id, arg])
            toolOutput = out
        } catch {
            toolOutput = error.localizedDescription
        }
    }

    func stopTool() async {
        guard let bridge else { return }
        try? await bridge.callVoid("StopTool")
        toolRunning = false
    }

    func loadHistory() async {
        guard let bridge else { return }
        do {
            runs = try await bridge.call("Runs")
            if selectedRun == nil, let first = runs.first?.name {
                await openRun(first)
            }
        } catch {
            errorText = error.localizedDescription
        }
    }

    func openRun(_ name: String) async {
        guard let bridge else { return }
        selectedRun = name
        do { runText = try await bridge.call("RunText", [name]) }
        catch { errorText = error.localizedDescription }
    }

    func loadSkills() async {
        guard let bridge else { return }
        do {
            skillsView = try await bridge.call("Skills")
            if selectedSkillName == nil {
                selectedSkillName = skillsView?.skills.first?.name
            }
        } catch {
            errorText = error.localizedDescription
        }
    }

    func skillAction(_ action: String, name: String = "", arg: String = "") async {
        guard let bridge else { return }
        skillBusy = true
        defer { skillBusy = false }
        do {
            actionOutput = try await bridge.call("SkillAction", [action, name, arg])
            await loadSkills()
        } catch {
            errorText = error.localizedDescription
        }
    }

    func loadConfigure() async {
        guard let bridge else { return }
        configureBusy = true
        defer { configureBusy = false }
        do {
            let cfg: ConfigureReport = try await bridge.call("Configure")
            configure = cfg
            let diskPending = cfg.disk.filter { !$0.ok }.count
            let toolPending = cfg.tools.filter(\.installed).reduce(0) { $0 + ($1.pending ?? 0) }
            configurePendingCount = diskPending + toolPending
        } catch {
            errorText = error.localizedDescription
        }
    }

    func configureApply(id: String, value: String = "") async {
        guard let bridge else { return }
        configureBusy = true
        defer { configureBusy = false }
        do {
            actionOutput = try await bridge.call("ConfigureApply", [id, value])
            await loadConfigure()
        } catch {
            errorText = error.localizedDescription
        }
    }

    func configureEnforce() async {
        guard let bridge else { return }
        configureBusy = true
        defer { configureBusy = false }
        do {
            actionOutput = try await bridge.call("ConfigureEnforce")
            await loadConfigure()
            await refreshMonitor()
        } catch {
            errorText = error.localizedDescription
        }
    }

    func loadAgents() async {
        guard let bridge else { return }
        do {
            let v: AgentsViewData = try await bridge.call("Agents")
            agentsView = v
            agentsLeftoverCount = v.count ?? 0
        } catch {
            errorText = error.localizedDescription
        }
    }

    func agentEnd(what: String, id: String) async {
        guard let bridge else { return }
        do {
            actionOutput = try await bridge.call("AgentEnd", [what, id])
            await loadAgents()
        } catch {
            errorText = error.localizedDescription
        }
    }

    private func handleEvent(_ data: Data) {
        guard let msg = try? JSONDecoder().decode(SessionMessage.self, from: data) else { return }
        if let st = msg.stats {
            sessionStats = st
        }
        switch msg.kind {
        case "closed", "done":
            sessionRunning = false
            sessionIdle = false
            sessionStatus = t("gui.done", fallback: "Done")
            Task { await refreshMonitor() }
        case "idle":
            sessionIdle = true
            sessionStatus = t("gui.waiting", fallback: "Waiting for your reply")
            return
        case "thinking":
            sessionIdle = false
            sessionStatus = t("gui.thinking", fallback: "Thinking…")
            if msg.text?.isEmpty != false { return }
        case "usage":
            return
        case "mode":
            if let m = msg.mode { sessionInfo.mode = m }
            return
        case "model":
            if let m = msg.text, !m.isEmpty { sessionInfo.model = m }
            return
        case "answered":
            if let id = msg.id { answeredIDs.insert(id) }
            return
        case "quit_ask":
            return
        default:
            break
        }
        if let seq = msg.seq, messages.contains(where: { $0.seq == seq }) {
            return
        }
        messages.append(msg)
        if msg.kind == "confirm" || msg.kind == "choice" || msg.kind == "password" {
            nav = .session
            NSApp.requestUserAttention(.informationalRequest)
        }
    }
}
