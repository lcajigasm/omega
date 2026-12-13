import SwiftUI

struct RootView: View {
    @EnvironmentObject private var state: AppState

    var body: some View {
        NavigationSplitView {
            List(selection: $state.nav) {
                Section {
                    ForEach(NavItem.allCases) { item in
                        Label(state.t(item.titleKey), systemImage: item.systemImage)
                            .tag(item)
                    }
                }
                if let info = state.info {
                    Section {
                        HStack(spacing: 8) {
                            Circle()
                                .fill(info.ready ? Color.green : Color.orange)
                                .frame(width: 8, height: 8)
                            Text(info.provider.isEmpty ? "—" : info.provider)
                                .font(.caption)
                                .foregroundStyle(.secondary)
                        }
                        Text("v\(info.version)")
                            .font(.caption2)
                            .foregroundStyle(.tertiary)
                        if info.demo {
                            Text(state.t("gui.demo"))
                                .font(.caption2)
                                .padding(.horizontal, 6)
                                .padding(.vertical, 2)
                                .background(Color.orange.opacity(0.2), in: Capsule())
                        }
                    }
                }
            }
            .navigationSplitViewColumnWidth(min: 180, ideal: 200, max: 260)
            .listStyle(.sidebar)
        } detail: {
            Group {
                switch state.nav {
                case .home: HomeView()
                case .session: SessionView()
                case .history: HistoryView()
                case .tools: ToolsView()
                case .skills: SkillsNativeView()
                case .configure: ConfigureView()
                case .agents: AgentsNativeView()
                case .system: SystemView()
                case .settings: SettingsView()
                }
            }
            .frame(maxWidth: .infinity, maxHeight: .infinity)
        }
        .overlay(alignment: .bottom) {
            if let err = state.errorText {
                Text(err)
                    .padding(10)
                    .background(.red.opacity(0.9), in: RoundedRectangle(cornerRadius: 8))
                    .foregroundStyle(.white)
                    .padding()
                    .onTapGesture { state.errorText = nil }
            }
        }
    }
}

struct HomeView: View {
    @EnvironmentObject private var state: AppState
    @AppStorage("omega-tour-done") private var tourDone = false

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 20) {
                VStack(alignment: .leading, spacing: 6) {
                    Text(state.t("gui.home.title"))
                        .font(.largeTitle.weight(.semibold))
                    Text(state.info?.tagline ?? "")
                        .foregroundStyle(.secondary)
                    if let last = state.info?.lastRun, !last.isEmpty {
                        Text(last)
                            .font(.caption)
                            .foregroundStyle(.tertiary)
                    }
                }

                if state.info?.lastRun?.isEmpty != false && !tourDone {
                    VStack(alignment: .leading, spacing: 8) {
                        Text(state.t("gui.home.tour.title")).font(.headline)
                        Text(state.t("gui.home.tour.body")).foregroundStyle(.secondary)
                        HStack {
                            Button(state.t("gui.home.tour.provider")) { state.nav = .settings }
                            Button(state.t("gui.home.tour.look")) {
                                tourDone = true
                                Task { await state.startTask("analyze") }
                            }
                                .disabled(!state.canStart)
                            Button(state.t("gui.home.tour.tidy")) {
                                tourDone = true
                                Task { await state.startTask("quick") }
                            }
                                .disabled(!state.canStart)
                            Spacer()
                            Button(state.t("gui.home.tour.dismiss")) { tourDone = true }
                        }
                    }
                    .padding(14)
                    .frame(maxWidth: .infinity, alignment: .leading)
                    .background(Color.accentColor.opacity(0.08), in: RoundedRectangle(cornerRadius: 10))
                }

                if !state.providerReady {
                    HStack(alignment: .top, spacing: 12) {
                        Image(systemName: "exclamationmark.triangle.fill")
                            .foregroundStyle(.orange)
                        VStack(alignment: .leading, spacing: 8) {
                            Text(state.t("gui.home.need_setup"))
                            Button(state.t("gui.setup_open")) { state.nav = .settings }
                                .buttonStyle(.borderedProminent)
                        }
                    }
                    .padding(14)
                    .frame(maxWidth: .infinity, alignment: .leading)
                    .background(Color.orange.opacity(0.12), in: RoundedRectangle(cornerRadius: 10))
                }

                Toggle(isOn: $state.dryRun) {
                    Text(state.t("gui.dry_run"))
                }
                .toggleStyle(.checkbox)

                if let tasks = state.info?.tasks {
                    LazyVGrid(columns: [GridItem(.adaptive(minimum: 220), spacing: 12)], spacing: 12) {
                        ForEach(tasks) { task in
                            Button {
                                Task { await state.startTask(task.id) }
                            } label: {
                                VStack(alignment: .leading, spacing: 6) {
                                    Text(task.title)
                                        .font(.headline)
                                        .foregroundStyle(.primary)
                                    Text(task.detail)
                                        .font(.caption)
                                        .foregroundStyle(.secondary)
                                        .multilineTextAlignment(.leading)
                                }
                                .frame(maxWidth: .infinity, alignment: .leading)
                                .padding(14)
                                .background(Color(nsColor: .controlBackgroundColor), in: RoundedRectangle(cornerRadius: 10))
                            }
                            .buttonStyle(.plain)
                            .disabled(!state.canStart)
                        }
                    }
                }

                HStack {
                    TextField(state.t("gui.ask"), text: $state.homeAsk)
                        .textFieldStyle(.roundedBorder)
                        .onSubmit { submitAsk() }
                    Button("Run") { submitAsk() }
                        .disabled(state.homeAsk.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty || !state.canStart)
                }
            }
            .padding(28)
            .frame(maxWidth: 900, alignment: .leading)
        }
        .background(Color(nsColor: .windowBackgroundColor))
    }

    private func submitAsk() {
        let p = state.homeAsk.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !p.isEmpty else { return }
        state.homeAsk = ""
        Task { await state.startTask("", prompt: p) }
    }
}

struct SessionView: View {
    @EnvironmentObject private var state: AppState

    var body: some View {
        VStack(spacing: 0) {
            HStack {
                VStack(alignment: .leading) {
                    Text(state.sessionInfo.task?.isEmpty == false ? state.sessionInfo.task! : state.t("gui.nav.session"))
                        .font(.headline)
                    Text([state.sessionInfo.provider, state.sessionInfo.model, state.sessionInfo.mode]
                        .compactMap { $0 }
                        .filter { !$0.isEmpty }
                        .joined(separator: " · "))
                        .font(.caption)
                        .foregroundStyle(.secondary)
                }
                Spacer()
                if state.sessionRunning {
                    Picker("", selection: Binding(
                        get: { state.sessionInfo.mode ?? "ask" },
                        set: { mode in Task { await state.setMode(mode) } }
                    )) {
                        Text(state.t("gui.mode.ask")).tag("ask")
                        Text(state.t("gui.mode.auto")).tag("auto")
                        Text(state.t("gui.mode.readonly")).tag("readonly")
                    }
                    .pickerStyle(.segmented)
                    .frame(maxWidth: 280)
                    Button(state.t("gui.stop"), role: .destructive) {
                        Task { await state.stopSession() }
                    }
                }
            }
            .padding()

            Divider()

            ScrollViewReader { proxy in
                ScrollView {
                    LazyVStack(alignment: .leading, spacing: 10) {
                        ForEach(state.messages, id: \.rowID) { msg in
                            MessageRow(msg: msg)
                                .id(msg.rowID)
                        }
                    }
                    .padding()
                }
                .onChange(of: state.messages.count) { _ in
                    if let last = state.messages.last {
                        withAnimation { proxy.scrollTo(last.rowID, anchor: .bottom) }
                    }
                }
            }

            Divider()
            HStack {
                TextField(state.t("gui.reply"), text: $state.prompt)
                    .textFieldStyle(.roundedBorder)
                    .onSubmit { Task { await state.sendReply() } }
                    .disabled(!state.sessionRunning)
                Button(state.t("gui.send")) {
                    Task { await state.sendReply() }
                }
                .disabled(!state.sessionRunning || state.prompt.isEmpty)
            }
            .padding()
        }
    }
}

struct MessageRow: View {
    @EnvironmentObject private var state: AppState
    let msg: SessionMessage

    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            switch msg.kind {
            case "assistant", "thinking", "error", "denied":
                Text(msg.text ?? "")
                    .textSelection(.enabled)
                    .foregroundStyle(msg.kind == "error" || msg.kind == "denied" ? .red : .primary)
            case "tool_start", "tool_end", "output":
                VStack(alignment: .leading, spacing: 2) {
                    Text([msg.tool, msg.command, msg.arg].compactMap { $0 }.filter { !$0.isEmpty }.joined(separator: " "))
                        .font(.caption.monospaced())
                        .foregroundStyle(.secondary)
                    if let text = msg.text, !text.isEmpty {
                        Text(text)
                            .font(.system(.caption, design: .monospaced))
                            .textSelection(.enabled)
                    }
                }
                .padding(8)
                .frame(maxWidth: .infinity, alignment: .leading)
                .background(Color.primary.opacity(0.04), in: RoundedRectangle(cornerRadius: 6))
            case "confirm":
                VStack(alignment: .leading, spacing: 8) {
                    Text(msg.reason ?? msg.command ?? msg.text ?? "")
                    HStack {
                        Button(state.t("ui.confirm")) {
                            Task { await state.confirm(id: msg.id ?? 0, decision: "approve") }
                        }
                        .buttonStyle(.borderedProminent)
                        Button(state.t("ui.always_note")) {
                            Task { await state.confirm(id: msg.id ?? 0, decision: "all") }
                        }
                        Button(state.t("ui.denied"), role: .destructive) {
                            Task { await state.confirm(id: msg.id ?? 0, decision: "deny") }
                        }
                    }
                }
                .padding()
                .background(Color.orange.opacity(0.12), in: RoundedRectangle(cornerRadius: 8))
            case "choice":
                VStack(alignment: .leading, spacing: 8) {
                    Text(msg.text ?? state.t("gui.choose"))
                    ForEach(msg.choices ?? []) { c in
                        Toggle(isOn: Binding(
                            get: { state.choicePicks.contains(c.id) },
                            set: { on in
                                if on { state.choicePicks.insert(c.id) } else { state.choicePicks.remove(c.id) }
                            }
                        )) {
                            VStack(alignment: .leading) {
                                Text(c.label)
                                if let d = c.detail, !d.isEmpty {
                                    Text(d).font(.caption).foregroundStyle(.secondary)
                                }
                            }
                        }
                    }
                    Button(state.t("gui.choose")) {
                        let picks = Array(state.choicePicks)
                        state.choicePicks = []
                        Task { await state.choose(id: msg.id ?? 0, picks: picks) }
                    }
                    .buttonStyle(.borderedProminent)
                }
                .padding()
                .background(Color.blue.opacity(0.08), in: RoundedRectangle(cornerRadius: 8))
            case "password":
                VStack(alignment: .leading, spacing: 8) {
                    Text(msg.text ?? "Password")
                    SecureField("Password", text: $state.passwordDraft)
                    HStack {
                        Button(state.t("gui.password_ok")) {
                            let secret = state.passwordDraft
                            state.passwordDraft = ""
                            Task { await state.password(id: msg.id ?? 0, secret: secret) }
                        }
                        .buttonStyle(.borderedProminent)
                        Button(state.t("gui.password_no")) {
                            state.passwordDraft = ""
                            Task { await state.password(id: msg.id ?? 0, secret: "") }
                        }
                    }
                }
                .padding()
                .background(Color.purple.opacity(0.08), in: RoundedRectangle(cornerRadius: 8))
            default:
                Text("\(msg.kind): \(msg.text ?? "")")
                    .font(.caption)
                    .foregroundStyle(.secondary)
            }
        }
    }
}

struct SystemView: View {
    @EnvironmentObject private var state: AppState

    var body: some View {
        List {
            if let check = state.check {
                Section(state.t("gui.nav.system")) {
                    Label(check.ok ? "OK" : "Issues", systemImage: check.ok ? "checkmark.circle.fill" : "exclamationmark.triangle.fill")
                        .foregroundStyle(check.ok ? .green : .orange)
                    ForEach(Array(check.lines.enumerated()), id: \.offset) { _, line in
                        Text(line).font(.caption.monospaced())
                    }
                }
            }
            if !state.notes.isEmpty {
                Section("Notes") {
                    Text(state.notes).textSelection(.enabled)
                }
            }
            Section("Steps") {
                ForEach(state.steps) { step in
                    Toggle(isOn: Binding(
                        get: { !step.skipped },
                        set: { on in Task { await state.skipStep(id: step.id, skip: !on) } }
                    )) {
                        VStack(alignment: .leading) {
                            Text(step.name)
                            Text("\(step.category) · \(step.risk)")
                                .font(.caption)
                                .foregroundStyle(.secondary)
                        }
                    }
                }
            }
        }
        .task { await state.loadSystem() }
    }
}

struct SettingsView: View {
    @EnvironmentObject private var state: AppState

    private var selected: ProviderStatus? {
        state.providers.first { $0.name == state.selectedProvider }
    }

    var body: some View {
        Form {
            Section {
                Text(state.t("gui.setup"))
                    .font(.title2.weight(.semibold))
                Text(state.t("gui.setup_intro"))
                    .foregroundStyle(.secondary)
                Picker(state.t("gui.home.provider"), selection: Binding(
                    get: { state.selectedProvider },
                    set: { state.selectProvider($0) }
                )) {
                    ForEach(state.providers) { p in
                        Text(p.label + (p.current ? " ★" : "")).tag(p.name)
                    }
                }
                if let p = selected {
                    if let status = p.status, !status.isEmpty {
                        Text(status).font(.caption).foregroundStyle(.secondary)
                    }
                    if !p.optionalKey || p.asksURL {
                        SecureField(state.t("gui.password") == "gui.password" ? "API key" : "API key", text: $state.setupKey)
                    }
                    if p.asksURL {
                        TextField("Base URL", text: $state.setupBaseURL)
                            .textFieldStyle(.roundedBorder)
                    }
                    if let url = p.keyURL, !url.isEmpty, let link = URL(string: url) {
                        Link("Get an API key", destination: link)
                    }
                }
                Button(state.t("gui.save")) {
                    Task { await state.saveSetup() }
                }
                .buttonStyle(.borderedProminent)
                .disabled(state.selectedProvider.isEmpty || state.setupBusy)
                ForEach(state.setupNotes, id: \.self) { note in
                    Text(note).font(.caption).foregroundStyle(.secondary)
                }
            } header: {
                Text(state.t("gui.setup"))
            }

            if let s = state.settings {
                Section {
                    Picker("Language", selection: Binding(
                        get: { s.language },
                        set: { v in Task { await state.setSetting(key: "language", value: v) } }
                    )) {
                        ForEach(state.info?.languages ?? []) { lang in
                            Text(lang.name).tag(lang.code)
                        }
                        Text("Auto").tag("auto")
                    }
                    Picker("Approval", selection: Binding(
                        get: { s.approval },
                        set: { v in Task { await state.setSetting(key: "approval", value: v) } }
                    )) {
                        Text(state.t("gui.approval.dangerous")).tag("dangerous")
                        Text(state.t("gui.approval.all")).tag("all")
                        Text(state.t("gui.approval.never")).tag("never")
                    }
                    LabeledContent("Model", value: s.model)
                    LabeledContent("Timeout", value: s.timeout)
                    LabeledContent("Config", value: s.path)
                        .textSelection(.enabled)
                }
            }
        }
        .formStyle(.grouped)
        .padding()
        .task { await state.loadSettings() }
    }
}

struct ToolsView: View {
    @EnvironmentObject private var state: AppState

    var body: some View {
        HSplitView {
            List(selection: $state.selectedTool) {
                ForEach(state.tools) { tool in
                    VStack(alignment: .leading) {
                        Text(tool.title ?? tool.id).font(.headline)
                        Text(tool.detail ?? "")
                            .font(.caption)
                            .foregroundStyle(.secondary)
                    }
                    .tag(Optional(tool.id))
                }
            }
            .frame(minWidth: 220)
            VStack(alignment: .leading, spacing: 12) {
                if let id = state.selectedTool, let tool = state.tools.first(where: { $0.id == id }) {
                    Text(tool.title ?? id).font(.title2)
                    Text(tool.command ?? "").font(.caption.monospaced()).foregroundStyle(.secondary)
                    if let hint = tool.arg, !hint.isEmpty {
                        TextField(hint, text: $state.toolArg).textFieldStyle(.roundedBorder)
                    }
                    Button("Run") {
                        Task { await state.runTool(id: id, arg: state.toolArg) }
                    }
                    .buttonStyle(.borderedProminent)
                }
                ScrollView {
                    Text(state.toolOutput)
                        .font(.system(.body, design: .monospaced))
                        .frame(maxWidth: .infinity, alignment: .leading)
                        .textSelection(.enabled)
                }
            }
            .padding()
        }
        .task { await state.loadTools() }
    }
}

struct HistoryView: View {
    @EnvironmentObject private var state: AppState

    var body: some View {
        HSplitView {
            List(selection: $state.selectedRun) {
                ForEach(state.runs) { run in
                    VStack(alignment: .leading) {
                        Text(run.title?.isEmpty == false ? run.title! : run.name)
                        Text(run.ago ?? run.time ?? "")
                            .font(.caption)
                            .foregroundStyle(.secondary)
                    }
                    .tag(Optional(run.name))
                }
            }
            .frame(minWidth: 220)
            ScrollView {
                Text(state.runText)
                    .font(.system(.body, design: .monospaced))
                    .frame(maxWidth: .infinity, alignment: .leading)
                    .padding()
                    .textSelection(.enabled)
            }
        }
        .task { await state.loadHistory() }
        .onChange(of: state.selectedRun) { name in
            if let name { Task { await state.openRun(name) } }
        }
    }
}

struct SkillsNativeView: View {
    @EnvironmentObject private var state: AppState

    var body: some View {
        List {
            if let agents = state.skillsView?.agents {
                Section("Agents") {
                    ForEach(agents) { a in
                        VStack(alignment: .leading) {
                            Text(a.name).font(.headline)
                            Text("\(a.skills) skills · \(a.installed ? "installed" : "missing")")
                                .font(.caption)
                                .foregroundStyle(.secondary)
                        }
                    }
                }
            }
            if let skills = state.skillsView?.skills {
                Section("Skills") {
                    ForEach(skills) { s in
                        VStack(alignment: .leading, spacing: 4) {
                            Text(s.name).font(.headline)
                            if let d = s.description, !d.isEmpty {
                                Text(d).font(.caption).foregroundStyle(.secondary)
                            }
                            HStack {
                                Button("Update") { Task { await state.skillAction("update", name: s.name) } }
                                Button("Remove", role: .destructive) { Task { await state.skillAction("remove", name: s.name) } }
                            }
                        }
                    }
                }
            }
            if !state.actionOutput.isEmpty {
                Section("Output") {
                    Text(state.actionOutput).font(.caption.monospaced()).textSelection(.enabled)
                }
            }
        }
        .task { await state.loadSkills() }
    }
}

struct ConfigureView: View {
    @EnvironmentObject private var state: AppState

    var body: some View {
        List {
            if let cfg = state.configure {
                if let disk = cfg.disk_text, !disk.isEmpty {
                    Section("Disk") {
                        Text(disk)
                        if let free = cfg.free_text, !free.isEmpty {
                            Text(free).foregroundStyle(.secondary)
                        }
                        Button("Enforce budgets") { Task { await state.configureEnforce() } }
                        ForEach(cfg.disk) { c in
                            configureRow(c)
                        }
                    }
                }
                Section("Tools") {
                    ForEach(cfg.tools.filter(\.installed)) { tool in
                        DisclosureGroup {
                            ForEach(tool.checks ?? []) { c in
                                configureRow(c)
                            }
                        } label: {
                            HStack {
                                Text(tool.name)
                                if let p = tool.pending, p > 0 {
                                    Text("\(p)")
                                        .font(.caption2)
                                        .padding(.horizontal, 6)
                                        .background(Color.orange.opacity(0.3), in: Capsule())
                                }
                            }
                        }
                    }
                }
            }
            if !state.actionOutput.isEmpty {
                Section("Output") {
                    Text(state.actionOutput).font(.caption.monospaced()).textSelection(.enabled)
                }
            }
        }
        .task { await state.loadConfigure() }
    }

    @ViewBuilder
    private func configureRow(_ c: ConfigureCheck) -> some View {
        VStack(alignment: .leading, spacing: 6) {
            HStack {
                Text(c.title).font(.headline)
                Spacer()
                Image(systemName: c.ok ? "checkmark.circle.fill" : "exclamationmark.circle")
                    .foregroundStyle(c.ok ? .green : .orange)
            }
            if let why = c.why, !why.isEmpty {
                Text(why).font(.caption).foregroundStyle(.secondary)
            }
            Text("Now: \(c.current ?? "—")")
                .font(.caption.monospaced())
            if let rec = c.recommended, !rec.isEmpty, !c.ok {
                Text("Recommended: \(rec)").font(.caption)
                if c.blocked == nil || c.blocked?.isEmpty == true {
                    Button("Apply") { Task { await state.configureApply(id: c.id) } }
                } else if let b = c.blocked {
                    Text(b).font(.caption).foregroundStyle(.red)
                }
            }
        }
        .padding(.vertical, 4)
    }
}

struct AgentsNativeView: View {
    @EnvironmentObject private var state: AppState

    var body: some View {
        List {
            if let v = state.agentsView {
                Section {
                    Text("\(v.count ?? 0) leftovers · \(v.memory ?? "—")")
                        .foregroundStyle(.secondary)
                    if (v.count ?? 0) > 0 {
                        Button("End all leftovers", role: .destructive) {
                            Task { await state.agentEnd(what: "all", id: "") }
                        }
                    }
                }
                if !v.sessions.isEmpty {
                    Section("Open sessions") {
                        ForEach(v.sessions, id: \.rowID) { s in
                            HStack {
                                VStack(alignment: .leading) {
                                    Text(s.title?.isEmpty == false ? s.title! : (s.agent ?? "session"))
                                    Text("pid \(s.pid) · \(s.status ?? "")")
                                        .font(.caption)
                                        .foregroundStyle(.secondary)
                                }
                                Spacer()
                                Button("End") {
                                    Task { await state.agentEnd(what: "session", id: "\(s.pid)") }
                                }
                            }
                        }
                    }
                }
                if !v.leftovers.isEmpty {
                    Section("Leftovers") {
                        ForEach(v.leftovers) { g in
                            HStack {
                                VStack(alignment: .leading) {
                                    Text(g.title?.isEmpty == false ? g.title! : (g.agent ?? g.id))
                                    Text([g.memory, g.age].compactMap { $0 }.joined(separator: " · "))
                                        .font(.caption)
                                        .foregroundStyle(.secondary)
                                }
                                Spacer()
                                Button("End", role: .destructive) {
                                    Task { await state.agentEnd(what: "group", id: g.id) }
                                }
                            }
                        }
                    }
                }
            }
            if !state.actionOutput.isEmpty {
                Section("Output") {
                    Text(state.actionOutput).font(.caption.monospaced()).textSelection(.enabled)
                }
            }
        }
        .task { await state.loadAgents() }
    }
}
