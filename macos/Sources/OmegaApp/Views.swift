import AppKit
import OmegaKit
import SwiftUI

struct RootView: View {
    @EnvironmentObject private var state: AppState

    var body: some View {
        NavigationSplitView {
            List(selection: $state.nav) {
                Section("Workspace") {
                    ForEach(NavItem.workspaceItems) { item in
                        sidebarRow(item)
                    }
                }
                Section("Maintenance") {
                    ForEach(NavItem.maintenanceItems) { item in
                        sidebarRow(item)
                    }
                }
                Section("System") {
                    ForEach(NavItem.systemItems) { item in
                        sidebarRow(item)
                    }
                }
                if let info = state.info {
                    Section {
                        Button {
                            state.nav = .settings
                        } label: {
                            HStack(spacing: 8) {
                                Circle()
                                    .fill(info.ready ? Color.green : Color.orange)
                                    .frame(width: 8, height: 8)
                                Text(info.provider.isEmpty ? "—" : info.provider)
                                    .font(.caption)
                                    .foregroundStyle(.secondary)
                                Spacer()
                            }
                        }
                        .buttonStyle(.plain)

                        if state.monitor.freePct > 0 {
                            VStack(alignment: .leading, spacing: 4) {
                                HStack {
                                    Text("Disk")
                                        .font(.caption2)
                                        .foregroundStyle(.secondary)
                                    Spacer()
                                    Text(state.monitor.freeHuman + " free")
                                        .font(.caption2)
                                        .foregroundStyle(.secondary)
                                }
                                ProgressView(value: state.monitor.usedFraction)
                                    .tint(state.monitor.alert == "critical" ? .red : (state.monitor.alert == "low" ? .orange : .accentColor))
                            }
                        }

                        HStack {
                            Text(info.version)
                                .font(.caption2)
                                .foregroundStyle(.tertiary)
                            Spacer()
                            if info.demo {
                                Text(state.t("gui.demo", fallback: "Demo"))
                                    .font(.caption2.weight(.medium))
                                    .padding(.horizontal, 6)
                                    .padding(.vertical, 2)
                                    .background(Color.orange.opacity(0.2), in: Capsule())
                            }
                        }
                    }
                }
            }
            .navigationSplitViewColumnWidth(min: 190, ideal: 215, max: 270)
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
            .navigationTitle(state.t(state.nav.titleKey))
            .toolbar {
                ToolbarItem(placement: .automatic) {
                    Button {
                        Task { await state.refreshCurrentView() }
                    } label: {
                        Image(systemName: "arrow.clockwise")
                    }
                    .help("Refresh (⌘R)")
                }
            }
        }
        .overlay(alignment: .bottom) {
            VStack(spacing: 8) {
                if let toast = state.toastText {
                    Text(toast)
                        .font(.callout.weight(.medium))
                        .padding(.horizontal, 14)
                        .padding(.vertical, 8)
                        .background(.regularMaterial, in: Capsule())
                        .shadow(radius: 4)
                        .transition(.move(edge: .bottom).combined(with: .opacity))
                }
                if let err = state.errorText {
                    HStack(spacing: 8) {
                        Image(systemName: "exclamationmark.triangle.fill")
                        Text(err)
                            .lineLimit(3)
                        Button {
                            state.errorText = nil
                        } label: {
                            Image(systemName: "xmark")
                        }
                        .buttonStyle(.plain)
                    }
                    .padding(.horizontal, 14)
                    .padding(.vertical, 10)
                    .background(.red.opacity(0.92), in: RoundedRectangle(cornerRadius: 10))
                    .foregroundStyle(.white)
                    .shadow(radius: 6)
                }
            }
            .padding()
            .animation(.easeInOut(duration: 0.2), value: state.toastText)
            .animation(.easeInOut(duration: 0.2), value: state.errorText)
        }
    }

    @ViewBuilder
    private func sidebarRow(_ item: NavItem) -> some View {
        HStack {
            Label(state.t(item.titleKey), systemImage: item.systemImage)
            Spacer()
            if item == .session && state.sessionRunning {
                Circle()
                    .fill(Color.accentColor)
                    .frame(width: 7, height: 7)
            } else if item == .configure && state.configurePendingCount > 0 {
                Text("\(state.configurePendingCount)")
                    .font(.caption2.weight(.semibold))
                    .padding(.horizontal, 6)
                    .padding(.vertical, 1)
                    .background(Color.orange.opacity(0.25), in: Capsule())
            } else if item == .agents && state.agentsLeftoverCount > 0 {
                Text("\(state.agentsLeftoverCount)")
                    .font(.caption2.weight(.semibold))
                    .padding(.horizontal, 6)
                    .padding(.vertical, 1)
                    .background(Color.orange.opacity(0.25), in: Capsule())
            }
        }
        .tag(item)
    }
}

private struct CompareModelsView: View {
    @EnvironmentObject private var state: AppState
    @State private var selected: ModelReview.Finding?

    var body: some View {
        VStack(alignment: .leading, spacing: 10) {
            Text(state.t("gui.review.title", fallback: "Compare models")).font(.headline)
            Text(state.t("gui.review.hint", fallback: "")).font(.callout).foregroundStyle(.secondary)
            HStack {
                TextField("openai:gpt-5.4-mini, anthropic:claude-sonnet-5-5", text: $state.reviewers)
                    .textFieldStyle(.roundedBorder)
                    .disabled(state.reviewing)
                    .onChange(of: state.reviewers) { _ in state.review = nil }
                if state.reviewing {
                    ProgressView().controlSize(.small)
                    Button(state.t("gui.stop", fallback: "Stop")) { Task { await state.stopSession() } }
                } else {
                    Button(state.t("gui.review.title", fallback: "Compare models")) { Task { await state.runReview() } }
                        .disabled(state.sessionRunning || state.reviewers.isEmpty)
                }
            }
            if !state.reviewStatus.isEmpty { Text(state.reviewStatus).textSelection(.enabled) }
            if let review = state.review {
                if let failed = review.failed {
                    Text(state.t("gui.review.failed", fallback: "Unavailable") + " · " + failed.joined(separator: ", ")).foregroundStyle(.orange)
                }
                if review.findings.isEmpty { Text(state.t("gui.review.empty", fallback: "No findings")) }
                ForEach(review.findings, id: \.action) { item in
                    Divider()
                    Text("\(item.votes.count)/\(review.requested) · \(item.action)").fontWeight(.medium)
                    Text(item.votes.joined(separator: ", ")).font(.caption).foregroundStyle(.secondary)
                    if let command = item.command, item.ticket != nil && !state.dryRun {
                        DisclosureGroup(state.t("gui.cfg.apply", fallback: "Apply")) {
                            VStack(alignment: .leading, spacing: 8) {
                                ScrollView { Text(command).font(.system(.caption, design: .monospaced)).textSelection(.enabled) }
                                    .frame(maxHeight: 140)
                                Button(state.t("gui.approve", fallback: "Run")) { selected = item }
                            }
                        }
                    }
                }
            }
        }
        .padding(14)
        .background(Color(nsColor: .controlBackgroundColor), in: RoundedRectangle(cornerRadius: 10))
        .alert(state.t("gui.review.bulk", fallback: "Update all eligible packages?"),
               isPresented: Binding(get: { selected != nil }, set: { if !$0 { selected = nil } }),
               presenting: selected) { item in
            Button(state.t("gui.deny", fallback: "Cancel"), role: .cancel) {}
            Button(state.t("gui.approve", fallback: "Run")) {
                if let ticket = item.ticket { Task { await state.runReview(ticket: ticket) } }
            }
        } message: { item in Text(item.action) }
    }
}

struct HomeView: View {
    @EnvironmentObject private var state: AppState
    @AppStorage("omega-tour-done") private var tourDone = false

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 22) {
                VStack(alignment: .leading, spacing: 6) {
                    Text(state.t("gui.home.title", fallback: "omega"))
                        .font(.largeTitle.weight(.semibold))
                    Text(state.info?.tagline ?? "")
                        .font(.title3)
                        .foregroundStyle(.secondary)
                    if let last = state.info?.lastRun, !last.isEmpty {
                        Text("\(state.t("gui.home.last_run", fallback: "Last run")): \(last)")
                            .font(.caption)
                            .foregroundStyle(.tertiary)
                    }
                }

                if !state.providerReady {
                    HStack(alignment: .center, spacing: 12) {
                        Image(systemName: "exclamationmark.triangle.fill")
                            .font(.title2)
                            .foregroundStyle(.orange)
                        VStack(alignment: .leading, spacing: 4) {
                            Text(state.t("gui.home.need_setup", fallback: "Configure an AI provider to start."))
                                .font(.headline)
                        }
                        Spacer()
                        Button(state.t("gui.setup_open", fallback: "Open Settings")) {
                            state.nav = .settings
                        }
                        .buttonStyle(.borderedProminent)
                    }
                    .padding(14)
                    .background(Color.orange.opacity(0.12), in: RoundedRectangle(cornerRadius: 12))
                }

                if state.info?.lastRun?.isEmpty != false && !tourDone {
                    VStack(alignment: .leading, spacing: 10) {
                        HStack {
                            Label(state.t("gui.home.tour.title", fallback: "Getting started"), systemImage: "sparkles")
                                .font(.headline)
                            Spacer()
                            Button(state.t("gui.home.tour.dismiss", fallback: "Dismiss")) { tourDone = true }
                                .buttonStyle(.borderless)
                        }
                        Text(state.t("gui.home.tour.body", fallback: "Choose a provider or run a read-only analysis first."))
                            .foregroundStyle(.secondary)
                        HStack(spacing: 10) {
                            Button(state.t("gui.home.tour.provider", fallback: "Provider")) { state.nav = .settings }
                            Button(state.t("gui.home.tour.look", fallback: "Analyze")) {
                                tourDone = true
                                Task { await state.startTask("analyze") }
                            }
                            .disabled(!state.canStart)
                            Button(state.t("gui.home.tour.tidy", fallback: "Quick maintenance")) {
                                tourDone = true
                                Task { await state.startTask("quick") }
                            }
                            .disabled(!state.canStart)
                        }
                    }
                    .padding(16)
                    .background(Color.accentColor.opacity(0.08), in: RoundedRectangle(cornerRadius: 12))
                }

                if let tasks = state.info?.tasks, let lead = tasks.first {
                    Button {
                        Task { await state.startTask(lead.id) }
                    } label: {
                        HStack(spacing: 16) {
                            Image(systemName: TaskSymbol.icon(for: lead.id))
                                .font(.system(size: 28, weight: .medium))
                                .foregroundStyle(.white)
                                .frame(width: 48, height: 48)
                                .background(Color.accentColor.gradient, in: RoundedRectangle(cornerRadius: 12))
                            VStack(alignment: .leading, spacing: 4) {
                                Text(lead.title)
                                    .font(.title3.weight(.semibold))
                                    .foregroundStyle(.primary)
                                Text(lead.detail)
                                    .font(.callout)
                                    .foregroundStyle(.secondary)
                                    .multilineTextAlignment(.leading)
                            }
                            Spacer()
                            Label(state.t("gui.home.start", fallback: "Start"), systemImage: "arrow.right")
                                .font(.callout.weight(.semibold))
                                .foregroundStyle(Color.accentColor)
                        }
                        .padding(16)
                        .background(Color(nsColor: .controlBackgroundColor), in: RoundedRectangle(cornerRadius: 12))
                        .overlay(
                            RoundedRectangle(cornerRadius: 12)
                                .strokeBorder(Color.accentColor.opacity(0.28), lineWidth: 1)
                        )
                    }
                    .buttonStyle(.plain)
                    .disabled(!state.canStart)

                    let rest = Array(tasks.dropFirst())
                    if !rest.isEmpty {
                        Text(state.t("gui.home.more", fallback: "More tasks"))
                            .font(.headline)
                            .foregroundStyle(.secondary)
                        LazyVGrid(columns: [GridItem(.adaptive(minimum: 220), spacing: 12)], spacing: 12) {
                            ForEach(rest) { task in
                                Button {
                                    Task { await state.startTask(task.id) }
                                } label: {
                                    VStack(alignment: .leading, spacing: 8) {
                                        HStack(spacing: 8) {
                                            Image(systemName: TaskSymbol.icon(for: task.id))
                                                .foregroundStyle(Color.accentColor)
                                            Text(task.title)
                                                .font(.headline)
                                                .foregroundStyle(.primary)
                                        }
                                        Text(task.detail)
                                            .font(.caption)
                                            .foregroundStyle(.secondary)
                                            .multilineTextAlignment(.leading)
                                    }
                                    .frame(maxWidth: .infinity, minHeight: 72, alignment: .topLeading)
                                    .padding(14)
                                    .background(Color(nsColor: .controlBackgroundColor), in: RoundedRectangle(cornerRadius: 10))
                                    .overlay(
                                        RoundedRectangle(cornerRadius: 10)
                                            .strokeBorder(Color.primary.opacity(0.06), lineWidth: 1)
                                    )
                                }
                                .buttonStyle(.plain)
                                .disabled(!state.canStart)
                            }
                        }
                    }
                }

                if state.info?.demo == false { CompareModelsView() }

                VStack(alignment: .leading, spacing: 10) {
                    Text(state.t("gui.home.ask_title", fallback: "Ask anything"))
                        .font(.headline)
                        .foregroundStyle(.secondary)
                    HStack(spacing: 10) {
                        TextField(state.t("gui.ask", fallback: "Describe what you want omega to do…"), text: $state.homeAsk)
                            .textFieldStyle(.roundedBorder)
                            .onSubmit { submitAsk() }
                        Button(state.t("gui.send", fallback: "Send")) { submitAsk() }
                            .buttonStyle(.borderedProminent)
                            .disabled(state.homeAsk.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty || !state.canStart)
                    }
                    Toggle(isOn: $state.dryRun) {
                        Text(state.t("gui.dry_run", fallback: "Dry run (make no changes)"))
                    }
                    .toggleStyle(.checkbox)
                    .disabled(state.reviewing)
                }
            }
            .padding(28)
            .frame(maxWidth: 960, alignment: .leading)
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
        if !state.sessionRunning && state.messages.isEmpty {
            VStack(spacing: 14) {
                Image(systemName: "text.bubble")
                    .font(.system(size: 40))
                    .foregroundStyle(.secondary)
                Text(state.t("gui.session.none", fallback: "No active session"))
                    .font(.title3)
                    .foregroundStyle(.secondary)
                Button(state.t("gui.nav.home", fallback: "Home")) {
                    state.nav = .home
                }
                .buttonStyle(.borderedProminent)
            }
            .frame(maxWidth: .infinity, maxHeight: .infinity)
        } else {
            VStack(spacing: 0) {
                HStack(spacing: 12) {
                    VStack(alignment: .leading, spacing: 2) {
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
                            Text(state.t("gui.mode.ask", fallback: "Ask")).tag("ask")
                            Text(state.t("gui.mode.auto", fallback: "Auto")).tag("auto")
                            Text(state.t("gui.mode.readonly", fallback: "Read-only")).tag("readonly")
                        }
                        .pickerStyle(.segmented)
                        .frame(maxWidth: 270)
                        Button(state.t("gui.stop", fallback: "Stop"), role: .destructive) {
                            Task { await state.stopSession() }
                        }
                        .buttonStyle(.bordered)
                    } else {
                        Button(state.t("gui.new", fallback: "New Session")) {
                            state.newSession()
                        }
                        .buttonStyle(.borderedProminent)
                    }
                }
                .padding(.horizontal, 16)
                .padding(.vertical, 12)

                Divider()

                ScrollViewReader { proxy in
                    ScrollView {
                        LazyVStack(alignment: .leading, spacing: 12) {
                            ForEach(state.messages, id: \.rowID) { msg in
                                MessageRow(msg: msg)
                                    .id(msg.rowID)
                            }
                        }
                        .padding(16)
                    }
                    .onChange(of: state.messages.count) { _ in
                        if let last = state.messages.last {
                            withAnimation(.easeOut(duration: 0.15)) {
                                proxy.scrollTo(last.rowID, anchor: .bottom)
                            }
                        }
                    }
                }

                Divider()

                HStack(spacing: 10) {
                    if state.sessionRunning && !state.sessionIdle {
                        ProgressView()
                            .controlSize(.small)
                    }
                    Text(state.sessionStatus)
                        .font(.caption)
                        .foregroundStyle(.secondary)
                    Spacer()
                    if let st = state.sessionStats {
                        let summary = MonitorUtil.formatStats(st)
                        if !summary.isEmpty {
                            Text(summary)
                                .font(.caption.monospacedDigit())
                                .foregroundStyle(.secondary)
                        }
                    }
                }
                .padding(.horizontal, 16)
                .padding(.vertical, 6)
                .background(Color(nsColor: .controlBackgroundColor).opacity(0.6))

                Divider()

                HStack(spacing: 10) {
                    TextField(state.t("gui.reply", fallback: "Reply to omega…"), text: $state.prompt)
                        .textFieldStyle(.roundedBorder)
                        .onSubmit { Task { await state.sendReply() } }
                        .disabled(!state.sessionRunning)
                    Button(state.t("gui.send", fallback: "Send")) {
                        Task { await state.sendReply() }
                    }
                    .buttonStyle(.borderedProminent)
                    .disabled(!state.sessionRunning || state.prompt.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty)
                }
                .padding(12)
            }
        }
    }
}

struct MessageRow: View {
    @EnvironmentObject private var state: AppState
    let msg: SessionMessage

    private var isAnswered: Bool {
        if let id = msg.id { return state.answeredIDs.contains(id) }
        return false
    }

    private var isExpandedBinding: Binding<Bool> {
        Binding(
            get: { !state.collapsedToolRowIDs.contains(msg.rowID) },
            set: { open in
                if open { state.collapsedToolRowIDs.remove(msg.rowID) }
                else { state.collapsedToolRowIDs.insert(msg.rowID) }
            }
        )
    }

    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            switch msg.kind {
            case "assistant":
                markdownText(msg.text ?? "")
                    .textSelection(.enabled)
                    .padding(12)
                    .frame(maxWidth: .infinity, alignment: .leading)
                    .background(Color(nsColor: .controlBackgroundColor), in: RoundedRectangle(cornerRadius: 10))
            case "thinking":
                Text(msg.text ?? "")
                    .font(.callout)
                    .foregroundStyle(.secondary)
                    .italic()
                    .textSelection(.enabled)
            case "error", "denied":
                Label(msg.reason ?? msg.text ?? msg.kind, systemImage: "exclamationmark.octagon.fill")
                    .foregroundStyle(.red)
                    .padding(10)
                    .frame(maxWidth: .infinity, alignment: .leading)
                    .background(Color.red.opacity(0.1), in: RoundedRectangle(cornerRadius: 8))
            case "tool_start", "tool_end", "output":
                DisclosureGroup(isExpanded: isExpandedBinding) {
                    if let text = msg.text, !text.isEmpty {
                        Text(text)
                            .font(.system(.caption, design: .monospaced))
                            .textSelection(.enabled)
                            .frame(maxWidth: .infinity, alignment: .leading)
                            .padding(.top, 4)
                    }
                } label: {
                    HStack(spacing: 8) {
                        Image(systemName: msg.kind == "tool_end"
                            ? (msg.failed == true ? "xmark.circle.fill" : "checkmark.circle.fill")
                            : "terminal")
                            .foregroundStyle(msg.kind == "tool_end" ? (msg.failed == true ? .red : .green) : .secondary)
                        Text([msg.tool, msg.command, msg.arg].compactMap { $0 }.filter { !$0.isEmpty }.joined(separator: " "))
                            .font(.caption.monospaced())
                            .lineLimit(2)
                        Spacer()
                        if let secs = msg.seconds, secs > 0 {
                            Text(String(format: "%.1fs", secs))
                                .font(.caption2.monospacedDigit())
                                .foregroundStyle(.secondary)
                        }
                        if let code = msg.exitCode, msg.kind == "tool_end" && code != 0 {
                            Text("exit \(code)")
                                .font(.caption2.monospaced())
                                .foregroundStyle(.red)
                        }
                    }
                }
                .padding(10)
                .background(Color.primary.opacity(0.04), in: RoundedRectangle(cornerRadius: 8))
            case "confirm":
                VStack(alignment: .leading, spacing: 10) {
                    HStack {
                        Label(msg.tool ?? "Confirm", systemImage: "shield.lefthalf.filled")
                            .font(.headline)
                        Spacer()
                        if let risk = msg.risk, !risk.isEmpty {
                            Text(risk)
                                .font(.caption2.weight(.semibold))
                                .padding(.horizontal, 8)
                                .padding(.vertical, 2)
                                .background(Color.orange.opacity(0.25), in: Capsule())
                        }
                    }
                    if let cmd = msg.command, !cmd.isEmpty {
                        Text(cmd)
                            .font(.system(.callout, design: .monospaced))
                            .textSelection(.enabled)
                            .padding(8)
                            .frame(maxWidth: .infinity, alignment: .leading)
                            .background(Color.primary.opacity(0.05), in: RoundedRectangle(cornerRadius: 6))
                    }
                    if let reason = msg.reason ?? msg.text, !reason.isEmpty {
                        Text(reason).foregroundStyle(.secondary)
                    }
                    if !isAnswered {
                        HStack(spacing: 10) {
                            Button(state.t("ui.confirm", fallback: "Approve")) {
                                Task { await state.confirm(id: msg.id ?? 0, decision: "approve") }
                            }
                            .buttonStyle(.borderedProminent)
                            if msg.always != true {
                                Button(state.t("ui.always_note", fallback: "Approve all")) {
                                    Task { await state.confirm(id: msg.id ?? 0, decision: "all") }
                                }
                            }
                            Button(state.t("ui.denied", fallback: "Deny"), role: .destructive) {
                                Task { await state.confirm(id: msg.id ?? 0, decision: "deny") }
                            }
                        }
                    } else {
                        Label("Answered", systemImage: "checkmark")
                            .font(.caption)
                            .foregroundStyle(.secondary)
                    }
                }
                .padding(14)
                .background(Color.orange.opacity(0.1), in: RoundedRectangle(cornerRadius: 10))
                .overlay(RoundedRectangle(cornerRadius: 10).strokeBorder(Color.orange.opacity(0.3)))
            case "choice":
                VStack(alignment: .leading, spacing: 10) {
                    Text(msg.text ?? state.t("gui.choose", fallback: "Choose"))
                        .font(.headline)
                    ForEach(msg.choices ?? []) { c in
                        Toggle(isOn: Binding(
                            get: { state.choicePicks.contains(c.id) },
                            set: { on in
                                if msg.multi != true {
                                    state.choicePicks = on ? [c.id] : []
                                } else {
                                    if on { state.choicePicks.insert(c.id) } else { state.choicePicks.remove(c.id) }
                                }
                            }
                        )) {
                            VStack(alignment: .leading, spacing: 2) {
                                HStack {
                                    Text(c.label).font(.body.weight(.medium))
                                    if let impact = c.impact, !impact.isEmpty {
                                        Text(impact).font(.caption).foregroundStyle(.secondary)
                                    }
                                }
                                if let d = c.detail, !d.isEmpty {
                                    Text(d).font(.caption).foregroundStyle(.secondary)
                                }
                            }
                        }
                        .disabled(isAnswered)
                    }
                    if !isAnswered {
                        HStack {
                            Button(state.t("gui.choose", fallback: "Confirm selection")) {
                                let picks = Array(state.choicePicks)
                                state.choicePicks = []
                                Task { await state.choose(id: msg.id ?? 0, picks: picks) }
                            }
                            .buttonStyle(.borderedProminent)
                            Button("Skip") {
                                state.choicePicks = []
                                Task { await state.choose(id: msg.id ?? 0, picks: []) }
                            }
                        }
                    } else {
                        Label("Answered", systemImage: "checkmark")
                            .font(.caption)
                            .foregroundStyle(.secondary)
                    }
                }
                .padding(14)
                .background(Color.accentColor.opacity(0.08), in: RoundedRectangle(cornerRadius: 10))
            case "password":
                VStack(alignment: .leading, spacing: 10) {
                    Label(msg.text ?? "Administrator password", systemImage: "lock.fill")
                        .font(.headline)
                    if !isAnswered {
                        SecureField("Password", text: $state.passwordDraft)
                            .textFieldStyle(.roundedBorder)
                            .onSubmit {
                                let secret = state.passwordDraft
                                state.passwordDraft = ""
                                Task { await state.password(id: msg.id ?? 0, secret: secret) }
                            }
                        HStack {
                            Button(state.t("gui.password_ok", fallback: "Submit")) {
                                let secret = state.passwordDraft
                                state.passwordDraft = ""
                                Task { await state.password(id: msg.id ?? 0, secret: secret) }
                            }
                            .buttonStyle(.borderedProminent)
                            Button(state.t("gui.password_no", fallback: "Skip")) {
                                state.passwordDraft = ""
                                Task { await state.password(id: msg.id ?? 0, secret: "") }
                            }
                        }
                    } else {
                        Label("Answered", systemImage: "checkmark")
                            .font(.caption)
                            .foregroundStyle(.secondary)
                    }
                }
                .padding(14)
                .background(Color.purple.opacity(0.08), in: RoundedRectangle(cornerRadius: 10))
            case "done", "closed":
                Label(state.t("gui.done", fallback: "Session finished"), systemImage: "checkmark.seal.fill")
                    .font(.caption)
                    .foregroundStyle(.secondary)
            default:
                if let text = msg.text, !text.isEmpty {
                    Text(text)
                        .font(.caption)
                        .foregroundStyle(.secondary)
                }
            }
        }
    }

    @ViewBuilder
    private func markdownText(_ raw: String) -> some View {
        if let attributed = try? AttributedString(
            markdown: raw,
            options: AttributedString.MarkdownParsingOptions(interpretedSyntax: .inlineOnlyPreservingWhitespace)
        ) {
            Text(attributed)
        } else {
            Text(raw)
        }
    }
}
