import Foundation
import SwiftUI

final class AppState: ObservableObject {
    @Published var nav: NavItem = .home
    @Published var info: Info?
    @Published var messages: [SessionMessage] = []
    @Published var sessionRunning = false
    @Published var sessionInfo = SessionInfo()
    @Published var errorText: String?
    @Published var dryRun = false
    @Published var prompt = ""
    @Published var settings: Settings?
    @Published var steps: [StepInfo] = []
    @Published var check: Check?
    @Published var notes = ""
    @Published var tools: [ToolInfo] = []
    @Published var toolOutput = ""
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
    @Published var configure: ConfigureReport?
    @Published var agentsView: AgentsViewData?
    @Published var actionOutput = ""
    @Published var providers: [ProviderStatus] = []
    @Published var selectedProvider = ""
    @Published var setupKey = ""
    @Published var setupBaseURL = ""
    @Published var setupNotes: [String] = []
    @Published var setupBusy = false
    /// True when Info says the provider can run (or demo mode).
    @Published var providerReady = false
    @Published var monitor = MonitorSnap()

    private var bridge: Bridge?
    private var monitorTask: Task<Void, Never>?

    var t: (String) -> String {
        { key in self.info?.text[key] ?? key }
    }

    func start(bridgeURL: URL, demo: Bool) {
        do {
            let b = try Bridge(bridgeURL: bridgeURL, demo: demo)
            b.onEvent = { [weak self] name, data in
                guard name == "omega" else { return }
                DispatchQueue.main.async {
                    self?.handleEvent(data)
                }
            }
            bridge = b
            Task { await refreshInfo() }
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
        !sessionRunning && providerReady
    }

    func startTask(_ task: String, prompt: String = "") async {
        guard let bridge else { return }
        do {
            messages = []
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

    func sendReply() async {
        guard let bridge, !prompt.isEmpty else { return }
        let text = prompt
        prompt = ""
        do {
            try await bridge.callVoid("Send", [text])
        } catch {
            errorText = error.localizedDescription
        }
    }

    func confirm(id: Int, decision: String) async {
        guard let bridge else { return }
        do { try await bridge.callVoid("Confirm", [id, decision]) }
        catch { errorText = error.localizedDescription }
    }

    func choose(id: Int, picks: [String]) async {
        guard let bridge else { return }
        do { try await bridge.callVoid("Choose", [id, picks]) }
        catch { errorText = error.localizedDescription }
    }

    func password(id: Int, secret: String) async {
        guard let bridge else { return }
        do { try await bridge.callVoid("Password", [id, secret]) }
        catch { errorText = error.localizedDescription }
    }

    func stopSession() async {
        guard let bridge else { return }
        do { try await bridge.callVoid("Stop") }
        catch { errorText = error.localizedDescription }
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
            await loadSettings()
        } catch {
            errorText = error.localizedDescription
        }
    }

    func loadSystem() async {
        guard let bridge else { return }
        do {
            steps = try await bridge.call("Steps")
            notes = try await bridge.call("Notes")
            check = try await bridge.call("Check")
        } catch {
            errorText = error.localizedDescription
        }
    }

    func skipStep(id: String, skip: Bool) async {
        guard let bridge else { return }
        do {
            try await bridge.callVoid("SkipStep", [id, skip])
            await loadSystem()
        } catch {
            errorText = error.localizedDescription
        }
    }

    func loadTools() async {
        guard let bridge else { return }
        do { tools = try await bridge.call("Tools") }
        catch { errorText = error.localizedDescription }
    }

    func runTool(id: String, arg: String) async {
        guard let bridge else { return }
        toolOutput = "…"
        do {
            let out: String = try await bridge.call("RunTool", [id, arg])
            toolOutput = out
        } catch {
            toolOutput = error.localizedDescription
        }
    }

    func loadHistory() async {
        guard let bridge else { return }
        do { runs = try await bridge.call("Runs") }
        catch { errorText = error.localizedDescription }
    }

    func openRun(_ name: String) async {
        guard let bridge else { return }
        selectedRun = name
        do { runText = try await bridge.call("RunText", [name]) }
        catch { errorText = error.localizedDescription }
    }

    func loadSkills() async {
        guard let bridge else { return }
        do { skillsView = try await bridge.call("Skills") }
        catch { errorText = error.localizedDescription }
    }

    func skillAction(_ action: String, name: String = "", arg: String = "") async {
        guard let bridge else { return }
        do {
            actionOutput = try await bridge.call("SkillAction", [action, name, arg])
            await loadSkills()
        } catch {
            errorText = error.localizedDescription
        }
    }

    func loadConfigure() async {
        guard let bridge else { return }
        do { configure = try await bridge.call("Configure") }
        catch { errorText = error.localizedDescription }
    }

    func configureApply(id: String, value: String = "") async {
        guard let bridge else { return }
        do {
            actionOutput = try await bridge.call("ConfigureApply", [id, value])
            await loadConfigure()
        } catch {
            errorText = error.localizedDescription
        }
    }

    func configureEnforce() async {
        guard let bridge else { return }
        do {
            actionOutput = try await bridge.call("ConfigureEnforce")
            await loadConfigure()
        } catch {
            errorText = error.localizedDescription
        }
    }

    func loadAgents() async {
        guard let bridge else { return }
        do { agentsView = try await bridge.call("Agents") }
        catch { errorText = error.localizedDescription }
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
        if msg.kind == "closed" || msg.kind == "done" {
            sessionRunning = false
        }
        if msg.kind == "quit_ask" {
            return
        }
        if let seq = msg.seq, messages.contains(where: { $0.seq == seq }) {
            return
        }
        messages.append(msg)
        if msg.kind == "confirm" || msg.kind == "choice" || msg.kind == "password" {
            nav = .session
        }
    }
}
