import OmegaKit
import SwiftUI

struct HistoryView: View {
    @EnvironmentObject private var state: AppState

    private var filteredRuns: [RunInfo] {
        let q = state.historySearch.trimmingCharacters(in: .whitespacesAndNewlines).lowercased()
        guard !q.isEmpty else { return state.runs }
        return state.runs.filter {
            $0.name.lowercased().contains(q)
                || ($0.title ?? "").lowercased().contains(q)
                || ($0.ago ?? "").lowercased().contains(q)
        }
    }

    private var activeRun: RunInfo? {
        state.runs.first { $0.name == state.selectedRun }
    }

    var body: some View {
        HSplitView {
            VStack(spacing: 0) {
                List(selection: $state.selectedRun) {
                    ForEach(filteredRuns) { run in
                        VStack(alignment: .leading, spacing: 3) {
                            Text(run.title?.isEmpty == false ? run.title! : run.name)
                                .font(.body.weight(.medium))
                                .lineLimit(1)
                            HStack {
                                Text(run.ago ?? run.time ?? "")
                                if let sz = run.size, sz > 0 {
                                    Text("· " + MonitorUtil.formatBytes(sz))
                                }
                            }
                            .font(.caption)
                            .foregroundStyle(.secondary)
                        }
                        .padding(.vertical, 2)
                        .tag(Optional(run.name))
                    }
                }
                .searchable(text: $state.historySearch, prompt: "Filter runs")
            }
            .frame(minWidth: 240, maxWidth: 340)

            VStack(spacing: 0) {
                if let run = activeRun {
                    HStack {
                        VStack(alignment: .leading, spacing: 2) {
                            Text(run.title?.isEmpty == false ? run.title! : run.name)
                                .font(.headline)
                            Text(run.ago ?? run.time ?? "")
                                .font(.caption)
                                .foregroundStyle(.secondary)
                        }
                        Spacer()
                        Button {
                            state.copyToClipboard(state.runText)
                        } label: {
                            Label(state.t("gui.copy", fallback: "Copy"), systemImage: "doc.on.doc")
                        }
                        .disabled(state.runText.isEmpty)
                    }
                    .padding(12)
                    Divider()
                    ScrollView {
                        Text(state.runText)
                            .font(.system(.body, design: .monospaced))
                            .frame(maxWidth: .infinity, alignment: .leading)
                            .padding(16)
                            .textSelection(.enabled)
                    }
                } else {
                    VStack(spacing: 10) {
                        Image(systemName: "clock.arrow.circlepath")
                            .font(.system(size: 36))
                            .foregroundStyle(.secondary)
                        Text(state.t("logs.empty", fallback: "Select a saved run"))
                            .foregroundStyle(.secondary)
                    }
                    .frame(maxWidth: .infinity, maxHeight: .infinity)
                }
            }
        }
        .task { await state.loadHistory() }
        .onChange(of: state.selectedRun) { name in
            if let name { Task { await state.openRun(name) } }
        }
    }
}

struct ToolsView: View {
    @EnvironmentObject private var state: AppState

    private var filteredTools: [ToolInfo] {
        let q = state.toolsSearch.trimmingCharacters(in: .whitespacesAndNewlines).lowercased()
        guard !q.isEmpty else { return state.tools }
        return state.tools.filter {
            ($0.title ?? $0.id).lowercased().contains(q)
                || ($0.detail ?? "").lowercased().contains(q)
                || ($0.group ?? "").lowercased().contains(q)
        }
    }

    private var groupedTools: [(String, [ToolInfo])] {
        var order: [String] = []
        var map: [String: [ToolInfo]] = [:]
        for tool in filteredTools {
            let g = (tool.group?.isEmpty == false) ? tool.group! : "Tools"
            if map[g] == nil { order.append(g) }
            map[g, default: []].append(tool)
        }
        return order.map { ($0, map[$0] ?? []) }
    }

    var body: some View {
        HSplitView {
            List(selection: $state.selectedTool) {
                ForEach(groupedTools, id: \.0) { group, items in
                    Section(group) {
                        ForEach(items) { tool in
                            VStack(alignment: .leading, spacing: 2) {
                                Text(tool.title ?? tool.id).font(.body.weight(.medium))
                                if let detail = tool.detail, !detail.isEmpty {
                                    Text(detail)
                                        .font(.caption)
                                        .foregroundStyle(.secondary)
                                        .lineLimit(2)
                                }
                            }
                            .padding(.vertical, 2)
                            .tag(Optional(tool.id))
                        }
                    }
                }
            }
            .searchable(text: $state.toolsSearch, prompt: "Filter tools")
            .frame(minWidth: 240, maxWidth: 340)

            VStack(alignment: .leading, spacing: 0) {
                if let id = state.selectedTool, let tool = state.tools.first(where: { $0.id == id }) {
                    VStack(alignment: .leading, spacing: 10) {
                        HStack {
                            VStack(alignment: .leading, spacing: 2) {
                                Text(tool.title ?? id).font(.title3.weight(.semibold))
                                if let detail = tool.detail, !detail.isEmpty {
                                    Text(detail).font(.caption).foregroundStyle(.secondary)
                                }
                            }
                            Spacer()
                            if !state.toolOutput.isEmpty {
                                Button {
                                    state.copyToClipboard(state.toolOutput)
                                } label: {
                                    Label(state.t("gui.copy", fallback: "Copy"), systemImage: "doc.on.doc")
                                }
                            }
                        }
                        if let cmd = tool.command, !cmd.isEmpty {
                            Text(cmd)
                                .font(.caption.monospaced())
                                .foregroundStyle(.secondary)
                                .textSelection(.enabled)
                        }
                        HStack(spacing: 10) {
                            if let hint = tool.arg, !hint.isEmpty {
                                TextField(tool.default ?? hint, text: $state.toolArg)
                                    .textFieldStyle(.roundedBorder)
                                    .onSubmit {
                                        if !state.toolRunning {
                                            Task { await state.runTool(id: id, arg: state.toolArg) }
                                        }
                                    }
                            }
                            if state.toolRunning {
                                ProgressView().controlSize(.small)
                                Button(state.t("gui.stop", fallback: "Stop"), role: .destructive) {
                                    Task { await state.stopTool() }
                                }
                            } else {
                                Button(state.t("gui.tools.run", fallback: "Run")) {
                                    Task { await state.runTool(id: id, arg: state.toolArg) }
                                }
                                .buttonStyle(.borderedProminent)
                            }
                        }
                    }
                    .padding(16)
                    Divider()
                    ScrollView {
                        Text(state.toolOutput.isEmpty ? " " : state.toolOutput)
                            .font(.system(.body, design: .monospaced))
                            .frame(maxWidth: .infinity, alignment: .leading)
                            .padding(16)
                            .textSelection(.enabled)
                    }
                } else {
                    VStack(spacing: 10) {
                        Image(systemName: "wrench.and.screwdriver")
                            .font(.system(size: 36))
                            .foregroundStyle(.secondary)
                        Text(state.t("gui.tools.pick", fallback: "Select a tool to run"))
                            .foregroundStyle(.secondary)
                    }
                    .frame(maxWidth: .infinity, maxHeight: .infinity)
                }
            }
        }
        .task { await state.loadTools() }
        .onChange(of: state.selectedTool) { newID in
            if let id = newID, let tool = state.tools.first(where: { $0.id == id }) {
                state.toolArg = tool.default ?? ""
            }
        }
    }
}

struct SkillsNativeView: View {
    @EnvironmentObject private var state: AppState

    private var activeSkill: SkillInfo? {
        state.skillsView?.skills.first { $0.name == state.selectedSkillName }
    }

    var body: some View {
        HSplitView {
            VStack(spacing: 0) {
                VStack(spacing: 8) {
                    HStack(spacing: 6) {
                        TextField(state.t("gui.skills.source_ph", fallback: "owner/repo or path"), text: $state.skillInstallSource)
                            .textFieldStyle(.roundedBorder)
                            .onSubmit { installSkill() }
                        Button(state.t("gui.skills.install", fallback: "Install")) { installSkill() }
                            .buttonStyle(.borderedProminent)
                            .disabled(state.skillInstallSource.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty || state.skillBusy)
                    }
                    HStack(spacing: 8) {
                        Button(state.t("gui.skills.sync_all", fallback: "Sync all")) {
                            Task { await state.skillAction("sync") }
                        }
                        .disabled(state.skillBusy)
                        Button(state.t("gui.skills.update_all", fallback: "Update all")) {
                            Task { await state.skillAction("update") }
                        }
                        .disabled(state.skillBusy)
                        Spacer()
                        if state.skillBusy { ProgressView().controlSize(.small) }
                    }
                }
                .padding(12)
                Divider()
                List(selection: $state.selectedSkillName) {
                    if let agents = state.skillsView?.agents, !agents.isEmpty {
                        Section(state.t("gui.skills.agents", fallback: "Agents")) {
                            ForEach(agents) { a in
                                HStack {
                                    Circle()
                                        .fill(a.installed ? Color.green : Color.secondary.opacity(0.4))
                                        .frame(width: 7, height: 7)
                                    Text(a.name).font(.callout)
                                    Spacer()
                                    Text("\(a.skills)").font(.caption).foregroundStyle(.secondary)
                                }
                            }
                        }
                    }
                    if let skills = state.skillsView?.skills {
                        Section("\(skills.count) Skills") {
                            ForEach(skills) { s in
                                HStack {
                                    VStack(alignment: .leading, spacing: 2) {
                                        Text(s.name).font(.body.weight(.medium))
                                        if let d = s.description, !d.isEmpty {
                                            Text(d).font(.caption).foregroundStyle(.secondary).lineLimit(1)
                                        }
                                    }
                                    Spacer()
                                    if let p = s.problems, p > 0 {
                                        Text("\(p)")
                                            .font(.caption2.weight(.semibold))
                                            .padding(.horizontal, 6)
                                            .padding(.vertical, 1)
                                            .background(Color.orange.opacity(0.25), in: Capsule())
                                    }
                                }
                                .tag(Optional(s.name))
                            }
                        }
                    }
                }
            }
            .frame(minWidth: 260, maxWidth: 360)

            ScrollView {
                VStack(alignment: .leading, spacing: 16) {
                    if let s = activeSkill {
                        HStack {
                            Text(s.name).font(.title2.weight(.semibold))
                            Spacer()
                            Button(state.t("gui.skills.sync", fallback: "Sync")) {
                                Task { await state.skillAction("sync", name: s.name) }
                            }
                            .disabled(state.skillBusy)
                            Button(state.t("gui.skills.update", fallback: "Update")) {
                                Task { await state.skillAction("update", name: s.name) }
                            }
                            .disabled(state.skillBusy)
                            Button(state.t("gui.skills.remove", fallback: "Remove"), role: .destructive) {
                                state.confirmRemoveSkill = s.name
                            }
                            .disabled(state.skillBusy)
                        }
                        if let desc = s.description, !desc.isEmpty {
                            Text(desc).foregroundStyle(.secondary).textSelection(.enabled)
                        }
                        if let src = s.source, !src.isEmpty {
                            GroupBox(state.t("gui.skills.source", fallback: "Source")) {
                                Text(src).font(.caption.monospaced()).textSelection(.enabled)
                                    .frame(maxWidth: .infinity, alignment: .leading)
                            }
                        }
                        if let places = s.places, !places.isEmpty {
                            GroupBox(state.t("gui.skills.places", fallback: "Locations")) {
                                VStack(alignment: .leading, spacing: 6) {
                                    ForEach(places) { p in
                                        HStack {
                                            Image(systemName: p.broken ? "exclamationmark.triangle.fill" : (p.link ? "link" : "folder"))
                                                .foregroundStyle(p.broken ? .red : .secondary)
                                            VStack(alignment: .leading) {
                                                Text(p.location).font(.callout.weight(.medium))
                                                Text(p.path).font(.caption.monospaced()).foregroundStyle(.secondary)
                                            }
                                            Spacer()
                                            Button {
                                                state.revealInFinder(p.path)
                                            } label: {
                                                Image(systemName: "folder.badge.questionmark")
                                            }
                                            .buttonStyle(.borderless)
                                            .help("Reveal in Finder")
                                        }
                                    }
                                }
                                .frame(maxWidth: .infinity, alignment: .leading)
                            }
                        }
                        if let visible = s.visible, !visible.isEmpty {
                            GroupBox(state.t("gui.skills.seen", fallback: "Visible to")) {
                                Text(visible.joined(separator: ", "))
                                    .frame(maxWidth: .infinity, alignment: .leading)
                            }
                        }
                        if let hidden = s.hidden, !hidden.isEmpty {
                            GroupBox(state.t("gui.skills.unseen", fallback: "Not visible to")) {
                                Text(hidden.joined(separator: ", "))
                                    .foregroundStyle(.secondary)
                                    .frame(maxWidth: .infinity, alignment: .leading)
                            }
                        }
                        if let notes = s.notes, !notes.isEmpty {
                            GroupBox(state.t("gui.skills.audit", fallback: "Audit")) {
                                VStack(alignment: .leading, spacing: 6) {
                                    ForEach(notes) { n in
                                        Label(n.text, systemImage: n.problem ? "exclamationmark.triangle.fill" : "info.circle")
                                            .foregroundStyle(n.problem ? .orange : .secondary)
                                            .font(.callout)
                                    }
                                }
                                .frame(maxWidth: .infinity, alignment: .leading)
                            }
                        }
                    } else {
                        Text(state.t("gui.skills.intro", fallback: "Select a skill to inspect"))
                            .foregroundStyle(.secondary)
                    }

                    if !state.actionOutput.isEmpty {
                        GroupBox("Output") {
                            Text(state.actionOutput)
                                .font(.caption.monospaced())
                                .textSelection(.enabled)
                                .frame(maxWidth: .infinity, alignment: .leading)
                        }
                    }
                }
                .padding(20)
            }
        }
        .task { await state.loadSkills() }
        .confirmationDialog(
            "Remove skill \(state.confirmRemoveSkill ?? "")?",
            isPresented: Binding(
                get: { state.confirmRemoveSkill != nil },
                set: { if !$0 { state.confirmRemoveSkill = nil } }
            )
        ) {
            Button("Remove", role: .destructive) {
                if let name = state.confirmRemoveSkill {
                    state.confirmRemoveSkill = nil
                    Task { await state.skillAction("remove", name: name) }
                }
            }
            Button("Cancel", role: .cancel) { state.confirmRemoveSkill = nil }
        }
    }

    private func installSkill() {
        let src = state.skillInstallSource.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !src.isEmpty else { return }
        state.skillInstallSource = ""
        Task { await state.skillAction("install", arg: src) }
    }
}

struct ConfigureView: View {
    @EnvironmentObject private var state: AppState

    var body: some View {
        List {
            if let cfg = state.configure {
                Section(state.t("gui.cfg.disk", fallback: "Disk budgets")) {
                    if let disk = cfg.disk_text, !disk.isEmpty {
                        Text(disk).font(.headline)
                    }
                    if let free = cfg.free_text, !free.isEmpty {
                        Text(free).foregroundStyle(.secondary)
                    }
                    HStack(spacing: 10) {
                        Button(state.t("gui.cfg.apply_all", fallback: "Apply all")) {
                            Task { await state.configureApply(id: "all") }
                        }
                        .buttonStyle(.borderedProminent)
                        .disabled(state.configureBusy)
                        Button(state.t("gui.cfg.enforce", fallback: "Enforce budgets")) {
                            Task { await state.configureEnforce() }
                        }
                        .disabled(state.configureBusy)
                        if state.configureBusy { ProgressView().controlSize(.small) }
                    }
                    ForEach(cfg.disk) { c in
                        configureRow(c, allowEmptyNow: true)
                    }
                }
                Section(state.t("gui.cfg.tools", fallback: "Tools")) {
                    ForEach(cfg.tools.filter(\.installed)) { tool in
                        DisclosureGroup {
                            ForEach(tool.checks ?? []) { c in
                                configureRow(c, allowEmptyNow: false)
                            }
                        } label: {
                            HStack {
                                Text(tool.name).font(.body.weight(.medium))
                                Spacer()
                                if let p = tool.pending, p > 0 {
                                    Text("\(p)")
                                        .font(.caption2.weight(.semibold))
                                        .padding(.horizontal, 7)
                                        .padding(.vertical, 1)
                                        .background(Color.orange.opacity(0.25), in: Capsule())
                                } else {
                                    Image(systemName: "checkmark.circle.fill")
                                        .foregroundStyle(.green)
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
    private func configureRow(_ c: ConfigureCheck, allowEmptyNow: Bool) -> some View {
        VStack(alignment: .leading, spacing: 6) {
            HStack {
                Text(c.title).font(.headline)
                Spacer()
                Image(systemName: c.ok ? "checkmark.circle.fill" : "exclamationmark.circle.fill")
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
                    HStack(spacing: 8) {
                        Button("Apply") { Task { await state.configureApply(id: c.id) } }
                            .disabled(state.configureBusy)
                        if allowEmptyNow {
                            Button("Empty now", role: .destructive) {
                                Task { await state.configureApply(id: c.id, value: "now") }
                            }
                            .disabled(state.configureBusy)
                        }
                    }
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
                if !v.supported {
                    Section {
                        Label(state.t("gui.agents.unsupported", fallback: "Process inspection is not supported on this OS."), systemImage: "info.circle")
                            .foregroundStyle(.secondary)
                    }
                } else {
                    Section(state.t("gui.agents.left", fallback: "Leftover processes")) {
                        HStack {
                            Text("\(v.count ?? 0) leftovers · \(v.memory ?? "—")")
                                .foregroundStyle(.secondary)
                            Spacer()
                            if (v.count ?? 0) > 0 {
                                Button(state.t("gui.agents.end_all", fallback: "End all leftovers"), role: .destructive) {
                                    state.confirmEndAll = true
                                }
                            }
                        }
                        if v.leftovers.isEmpty {
                            Label("No leftover agent processes found", systemImage: "checkmark.circle.fill")
                                .foregroundStyle(.green)
                        } else {
                            ForEach(v.leftovers) { g in
                                HStack {
                                    VStack(alignment: .leading, spacing: 2) {
                                        Text(g.title?.isEmpty == false ? g.title! : (g.agent ?? g.id))
                                            .font(.body.weight(.medium))
                                        Text([g.agent, g.project, g.memory, g.age].compactMap { $0 }.filter { !$0.isEmpty }.joined(separator: " · "))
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

                    Section(state.t("gui.agents.open", fallback: "Open sessions")) {
                        HStack {
                            Picker(state.t("gui.agents.idle_after", fallback: "Idle longer than"), selection: $state.agentsIdleMinutes) {
                                Text("30 min").tag(30)
                                Text("1 h").tag(60)
                                Text("2 h").tag(120)
                                Text("4 h").tag(240)
                                Text("8 h").tag(480)
                            }
                            .frame(maxWidth: 260)
                            Spacer()
                            Button(state.t("gui.agents.end_idle", fallback: "End idle")) {
                                Task { await state.agentEnd(what: "idle", id: "\(state.agentsIdleMinutes)") }
                            }
                        }
                        if v.sessions.isEmpty {
                            Text(state.t("gui.agents.none_open", fallback: "No open agent sessions"))
                                .foregroundStyle(.secondary)
                        } else {
                            ForEach(v.sessions, id: \.rowID) { s in
                                HStack {
                                    VStack(alignment: .leading, spacing: 2) {
                                        Text(s.title?.isEmpty == false ? s.title! : (s.agent ?? "session"))
                                            .font(.body.weight(.medium))
                                        Text(["pid \(s.pid)", s.state ?? s.status, s.memory, s.age].compactMap { $0 }.filter { !$0.isEmpty }.joined(separator: " · "))
                                            .font(.caption)
                                            .foregroundStyle(.secondary)
                                    }
                                    Spacer()
                                    if s.current != true {
                                        Button("End") {
                                            Task { await state.agentEnd(what: "session", id: "\(s.pid)") }
                                        }
                                    }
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
        .confirmationDialog("End all leftover agent processes?", isPresented: $state.confirmEndAll) {
            Button("End all", role: .destructive) {
                Task { await state.agentEnd(what: "all", id: "") }
            }
            Button("Cancel", role: .cancel) {}
        }
    }
}
