import OmegaKit
import SwiftUI

struct SystemView: View {
    @EnvironmentObject private var state: AppState

    private let weekdays = ["mon", "tue", "wed", "thu", "fri", "sat", "sun"]

    private var filteredSteps: [StepInfo] {
        let q = state.stepSearch.trimmingCharacters(in: .whitespacesAndNewlines).lowercased()
        guard !q.isEmpty else { return state.steps }
        return state.steps.filter {
            $0.name.lowercased().contains(q)
                || $0.id.lowercased().contains(q)
                || $0.category.lowercased().contains(q)
        }
    }

    var body: some View {
        List {
            // 1. Doctor / Setup Check
            Section {
                HStack {
                    if let check = state.check {
                        Label(
                            check.ok ? "Healthy" : "Issues found",
                            systemImage: check.ok ? "checkmark.circle.fill" : "exclamationmark.triangle.fill"
                        )
                        .foregroundStyle(check.ok ? .green : .orange)
                        .font(.headline)
                    } else {
                        Text(state.t("gui.system.check_intro", fallback: "Verify omega configuration and provider."))
                            .foregroundStyle(.secondary)
                    }
                    Spacer()
                    if state.checkBusy { ProgressView().controlSize(.small) }
                    Button(state.t("gui.system.run", fallback: "Run check")) {
                        Task { await state.runCheck() }
                    }
                    .disabled(state.checkBusy)
                }
                if let lines = state.check?.lines {
                    ForEach(Array(lines.enumerated()), id: \.offset) { _, line in
                        Text(line).font(.caption.monospaced()).textSelection(.enabled)
                    }
                }
            } header: {
                Text(state.t("gui.system.check", fallback: "System check"))
            }

            // 2. Native DiskTree Visual Scanner
            Section {
                HStack(spacing: 8) {
                    TextField(state.t("gui.disk.folder", fallback: "Folder (default: Home)"), text: $state.diskFolder)
                        .textFieldStyle(.roundedBorder)
                        .onSubmit { Task { await state.scanDiskTree() } }
                    Button("Browse…") {
                        if let path = state.pickFolder(initial: state.diskFolder) {
                            state.diskFolder = path
                        }
                    }
                    Button(state.t("gui.disk.scan", fallback: "Scan")) {
                        Task { await state.scanDiskTree() }
                    }
                    .buttonStyle(.borderedProminent)
                    .disabled(state.diskBusy)
                    if state.diskBusy { ProgressView().controlSize(.small) }
                }
                Toggle(state.t("gui.disk.all", fallback: "Include caches and heavy directories"), isOn: $state.diskAll)

                if let report = state.diskReport {
                    let entries = report.entries ?? []
                    let maxSize = max(1, entries.map(\.size).max() ?? 1)
                    Text("\(report.folder) · \(entries.count) items")
                        .font(.caption.monospaced())
                        .foregroundStyle(.secondary)
                    ForEach(entries) { entry in
                        HStack(spacing: 10) {
                            if entry.trashable {
                                Toggle("", isOn: Binding(
                                    get: { state.diskSelectedPaths.contains(entry.path) },
                                    set: { on in
                                        if on { state.diskSelectedPaths.insert(entry.path) }
                                        else { state.diskSelectedPaths.remove(entry.path) }
                                    }
                                ))
                                .labelsHidden()
                                .toggleStyle(.checkbox)
                            } else {
                                Image(systemName: "lock.fill")
                                    .font(.caption)
                                    .foregroundStyle(.tertiary)
                                    .frame(width: 16)
                            }
                            VStack(alignment: .leading, spacing: 3) {
                                HStack {
                                    Text(entry.name).font(.body.weight(.medium)).lineLimit(1)
                                    Spacer()
                                    Text(MonitorUtil.formatBytes(entry.size))
                                        .font(.caption.monospacedDigit())
                                        .foregroundStyle(.secondary)
                                }
                                ProgressView(value: Double(entry.size) / Double(maxSize))
                                    .tint(.accentColor)
                            }
                            Button {
                                state.revealInFinder(entry.path)
                            } label: {
                                Image(systemName: "folder")
                            }
                            .buttonStyle(.borderless)
                            .help("Reveal in Finder")
                        }
                        .padding(.vertical, 2)
                    }
                    if let more = report.more, more > 0 {
                        Text("+\(more) smaller items")
                            .font(.caption)
                            .foregroundStyle(.secondary)
                    }
                    if !entries.isEmpty {
                        HStack {
                            Toggle(state.t("gui.dry_run", fallback: "Dry run"), isOn: $state.diskDryRun)
                                .toggleStyle(.checkbox)
                            Spacer()
                            Button(
                                "\(state.t("gui.disk.pick", fallback: "Move to Trash")) (\(state.diskSelectedPaths.count))",
                                role: .destructive
                            ) {
                                if state.diskDryRun {
                                    Task { await state.trashSelectedDiskPaths() }
                                } else {
                                    state.confirmTrash = true
                                }
                            }
                            .disabled(state.diskSelectedPaths.isEmpty || state.diskBusy)
                        }
                    }
                }

                if !state.diskMoveResults.isEmpty {
                    ForEach(state.diskMoveResults) { res in
                        Label("\(res.path): \(res.detail)", systemImage: res.ok ? "checkmark.circle.fill" : "xmark.circle.fill")
                            .font(.caption.monospaced())
                            .foregroundStyle(res.ok ? .green : .red)
                    }
                }
            } header: {
                Text(state.t("gui.disk.title", fallback: "Disk usage"))
            }

            // 3. Routines Editor
            Section {
                HStack(spacing: 8) {
                    if let routines = state.routinesInfo?.routines, !routines.isEmpty {
                        Picker("Routine", selection: $state.selectedRoutineName) {
                            ForEach(routines) { r in
                                Text(r.name + (r.default ? " ★" : "")).tag(r.name)
                            }
                        }
                        .frame(maxWidth: 260)
                    }
                    TextField(state.t("gui.routines.new_ph", fallback: "New routine name"), text: $state.newRoutineName)
                        .textFieldStyle(.roundedBorder)
                    Button(state.t("gui.routines.new", fallback: "Create")) {
                        let clean = state.newRoutineName.trimmingCharacters(in: .whitespacesAndNewlines)
                        guard !clean.isEmpty else { return }
                        state.selectedRoutineName = clean
                        state.draftStepIDs = []
                        state.draftStopOnFail = []
                        state.draftOnlyBelowGB = 0
                        state.draftDays = []
                        state.routineDirty = true
                        state.newRoutineName = ""
                    }
                    .disabled(state.newRoutineName.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty)
                }

                if !state.selectedRoutineName.isEmpty {
                    ForEach(Array(state.draftStepIDs.enumerated()), id: \.offset) { idx, stepID in
                        HStack {
                            Text("\(idx + 1).").font(.caption.monospacedDigit()).foregroundStyle(.secondary)
                            Text(state.steps.first(where: { $0.id == stepID })?.name ?? stepID)
                            Spacer()
                            Toggle("Stop on fail", isOn: Binding(
                                get: { state.draftStopOnFail.contains(stepID) },
                                set: { on in
                                    if on { state.draftStopOnFail.insert(stepID) } else { state.draftStopOnFail.remove(stepID) }
                                    state.routineDirty = true
                                }
                            ))
                            .toggleStyle(.checkbox)
                            Button {
                                if idx > 0 {
                                    state.draftStepIDs.swapAt(idx, idx - 1)
                                    state.routineDirty = true
                                }
                            } label: { Image(systemName: "arrow.up") }
                            .buttonStyle(.borderless)
                            .disabled(idx == 0)
                            Button {
                                if idx + 1 < state.draftStepIDs.count {
                                    state.draftStepIDs.swapAt(idx, idx + 1)
                                    state.routineDirty = true
                                }
                            } label: { Image(systemName: "arrow.down") }
                            .buttonStyle(.borderless)
                            .disabled(idx + 1 >= state.draftStepIDs.count)
                            Button(role: .destructive) {
                                state.draftStepIDs.remove(at: idx)
                                state.draftStopOnFail.remove(stepID)
                                state.routineDirty = true
                            } label: { Image(systemName: "trash") }
                            .buttonStyle(.borderless)
                        }
                    }

                    Menu("Add step…") {
                        ForEach(state.steps.filter { !state.draftStepIDs.contains($0.id) }) { step in
                            Button("\(step.name) (\(step.risk))") {
                                state.draftStepIDs.append(step.id)
                                state.routineDirty = true
                            }
                        }
                    }

                    HStack {
                        Text(state.t("gui.routines.below", fallback: "Only below free GB (0 = always)"))
                        Spacer()
                        TextField("0", value: $state.draftOnlyBelowGB, format: .number)
                            .textFieldStyle(.roundedBorder)
                            .frame(width: 80)
                            .onChange(of: state.draftOnlyBelowGB) { _ in state.routineDirty = true }
                    }

                    HStack(spacing: 6) {
                        Text(state.t("gui.routines.days", fallback: "Weekdays"))
                        Spacer()
                        ForEach(weekdays, id: \.self) { day in
                            let on = state.draftDays.contains(day)
                            Button(day.capitalized) {
                                if on { state.draftDays.remove(day) } else { state.draftDays.insert(day) }
                                state.routineDirty = true
                            }
                            .buttonStyle(.bordered)
                            .tint(on ? .accentColor : .secondary)
                        }
                    }

                    HStack {
                        Text("omega custom --routine \(state.selectedRoutineName)")
                            .font(.caption.monospaced())
                            .foregroundStyle(.secondary)
                            .textSelection(.enabled)
                        Spacer()
                        if state.routineDirty {
                            Text(state.t("gui.routines.unsaved", fallback: "Unsaved"))
                                .font(.caption)
                                .foregroundStyle(.orange)
                        }
                        Button(state.t("gui.routines.save", fallback: "Save routine")) {
                            let days = weekdays.filter { state.draftDays.contains($0) }
                            let stops = state.draftStepIDs.filter { state.draftStopOnFail.contains($0) }
                            Task {
                                await state.saveRoutine(
                                    name: state.selectedRoutineName,
                                    ids: state.draftStepIDs,
                                    stopOnFail: stops,
                                    onlyBelowGB: max(0, state.draftOnlyBelowGB),
                                    days: days
                                )
                                state.routineDirty = false
                            }
                        }
                        .buttonStyle(.borderedProminent)
                    }
                }
            } header: {
                Text(state.t("gui.routines.title", fallback: "Routines"))
            }

            // 4. Maintenance Steps
            Section {
                ForEach(filteredSteps) { step in
                    Toggle(isOn: Binding(
                        get: { !step.skipped },
                        set: { on in Task { await state.skipStep(id: step.id, skip: !on) } }
                    )) {
                        HStack {
                            VStack(alignment: .leading, spacing: 2) {
                                Text(step.name).font(.body.weight(.medium))
                                Text("\(step.category) · \(step.risk)" + (step.installed ? "" : " · not installed"))
                                    .font(.caption)
                                    .foregroundStyle(.secondary)
                            }
                            Spacer()
                            if step.dangerous {
                                Text(step.risk)
                                    .font(.caption2.weight(.semibold))
                                    .padding(.horizontal, 6)
                                    .padding(.vertical, 1)
                                    .background(Color.orange.opacity(0.22), in: Capsule())
                            }
                        }
                    }
                }
            } header: {
                Text("\(state.t("gui.system.steps", fallback: "Maintenance steps")) (\(filteredSteps.count))")
            }

            // 5. Machine Notes
            Section {
                if state.notes.isEmpty {
                    Text(state.t("notes.empty", fallback: "No notes recorded yet."))
                        .foregroundStyle(.secondary)
                } else {
                    Text(state.notes)
                        .font(.caption.monospaced())
                        .textSelection(.enabled)
                    Button(state.t("gui.system.notes_clear", fallback: "Clear notes"), role: .destructive) {
                        state.confirmClearNotes = true
                    }
                }
            } header: {
                Text(state.t("gui.system.notes", fallback: "Notes"))
            }
        }
        .searchable(text: $state.stepSearch, prompt: "Filter maintenance steps")
        .task {
            await state.loadSystem()
            state.loadRoutineDraft()
        }
        .onChange(of: state.selectedRoutineName) { _ in state.loadRoutineDraft() }
        .confirmationDialog("Move \(state.diskSelectedPaths.count) selected items to Trash?", isPresented: $state.confirmTrash) {
            Button("Move to Trash", role: .destructive) {
                Task { await state.trashSelectedDiskPaths() }
            }
            Button("Cancel", role: .cancel) {}
        }
        .confirmationDialog("Clear saved machine notes?", isPresented: $state.confirmClearNotes) {
            Button("Clear notes", role: .destructive) {
                Task { await state.clearNotes() }
            }
            Button("Cancel", role: .cancel) {}
        }
    }
}

struct SettingsView: View {
    @EnvironmentObject private var state: AppState

    private var selected: ProviderStatus? {
        state.providers.first { $0.name == state.selectedProvider }
    }

    @State private var ratioDraft: String?
    private let efforts = ["", "low", "medium", "high", "xhigh", "max"]
    private let timeouts = ["30s", "1m", "2m", "5m", "10m", "15m"]

    var body: some View {
        Form {
            Section {
                Text(state.t("gui.setup_intro", fallback: "Choose your AI provider and credentials."))
                    .foregroundStyle(.secondary)
                Picker(state.t("gui.home.provider", fallback: "Provider"), selection: Binding(
                    get: { state.selectedProvider },
                    set: { state.selectProvider($0) }
                )) {
                    ForEach(state.providers) { p in
                        Text(p.label + (p.current ? " ★" : "")).tag(p.name)
                    }
                }
                if let p = selected {
                    if let status = p.status, !status.isEmpty {
                        Label(status, systemImage: p.hasKey || p.local ? "checkmark.circle.fill" : "key.fill")
                            .font(.caption)
                            .foregroundStyle(p.hasKey || p.local ? .green : .secondary)
                    }
                    if !p.optionalKey || p.asksURL {
                        SecureField("API key", text: $state.setupKey)
                    }
                    if p.asksURL {
                        TextField("Base URL", text: $state.setupBaseURL)
                            .textFieldStyle(.roundedBorder)
                    } else {
                        DisclosureGroup(state.t("gui.base_url_optional", fallback: "Custom base URL (optional)"), isExpanded: $state.showAdvancedURL) {
                            TextField("https://api.example.com/v1", text: $state.setupBaseURL)
                                .textFieldStyle(.roundedBorder)
                        }
                    }
                    if let url = p.keyURL, !url.isEmpty, let link = URL(string: url) {
                        Link("Get an API key ↗", destination: link)
                    }
                }
                HStack {
                    Button(state.t("gui.save", fallback: "Save provider")) {
                        Task { await state.saveSetup() }
                    }
                    .buttonStyle(.borderedProminent)
                    .disabled(state.selectedProvider.isEmpty || state.setupBusy)
                    if state.setupBusy { ProgressView().controlSize(.small) }
                }
                ForEach(state.setupNotes, id: \.self) { note in
                    Text(note).font(.caption).foregroundStyle(.secondary)
                }
            } header: {
                Text(state.t("gui.setup", fallback: "Provider"))
            }

            if let s = state.settings {
                Section {
                    if !state.models.isEmpty {
                        Picker(state.t("gui.set.model", fallback: "Model"), selection: Binding(
                            get: { s.model },
                            set: { v in Task { await state.setModel(v) } }
                        )) {
                            ForEach(state.models) { m in
                                Text(m.badge?.isEmpty == false ? "\(m.label) (\(m.badge!))" : m.label)
                                    .tag(m.id)
                            }
                        }
                    } else {
                        LabeledContent("Model", value: s.model)
                    }
                    HStack {
                        TextField(state.t("gui.set.model_custom_ph", fallback: "Custom model ID"), text: $state.customModel)
                            .textFieldStyle(.roundedBorder)
                        Button(state.t("gui.set.model_apply", fallback: "Apply")) {
                            let m = state.customModel.trimmingCharacters(in: .whitespacesAndNewlines)
                            guard !m.isEmpty else { return }
                            state.customModel = ""
                            Task { await state.setModel(m) }
                        }
                        .disabled(state.customModel.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty)
                    }
                } header: {
                    Text(state.t("gui.set.model", fallback: "Model"))
                }

                Section {
                    Picker(state.t("gui.set.language", fallback: "Language"), selection: Binding(
                        get: { s.language },
                        set: { v in Task { await state.setSetting(key: "language", value: v) } }
                    )) {
                        Text("Auto").tag("auto")
                        ForEach(state.info?.languages ?? []) { lang in
                            Text(lang.name).tag(lang.code)
                        }
                    }
                    Picker(state.t("gui.set.approval", fallback: "Approval"), selection: Binding(
                        get: { s.approval },
                        set: { v in Task { await state.setSetting(key: "approval", value: v) } }
                    )) {
                        Text(state.t("gui.approval.dangerous", fallback: "Dangerous")).tag("dangerous")
                        Text(state.t("gui.approval.all", fallback: "All")).tag("all")
                        Text(state.t("gui.approval.never", fallback: "Never")).tag("never")
                    }
                    Picker(state.t("gui.set.effort", fallback: "Reasoning effort"), selection: Binding(
                        get: { s.effort ?? "" },
                        set: { v in Task { await state.setSetting(key: "effort", value: v) } }
                    )) {
                        ForEach(efforts, id: \.self) { eff in
                            Text(eff.isEmpty ? "Default" : eff.capitalized).tag(eff)
                        }
                    }
                    Picker(state.t("gui.set.timeout", fallback: "Command timeout"), selection: Binding(
                        get: { timeouts.contains(s.timeout) ? s.timeout : "2m" },
                        set: { v in Task { await state.setSetting(key: "command_timeout", value: v) } }
                    )) {
                        ForEach(timeouts, id: \.self) { t in
                            Text(t).tag(t)
                        }
                    }
                    Toggle(state.t("gui.set.catalog", fallback: "Download public model catalog"), isOn: Binding(
                        get: { s.catalog },
                        set: { on in Task { await state.setSetting(key: "model_catalog", value: on ? "live" : "off") } }
                    ))
                    let ratio = String(s.smartCostRatio ?? 2)
                    LabeledContent {
                        HStack {
                            TextField("2", text: Binding(
                                get: { ratioDraft ?? ratio },
                                set: { ratioDraft = $0 }
                            ))
                            .accessibilityLabel(state.t("gui.set.ratio", fallback: "Diagnostic price multiplier"))
                            .multilineTextAlignment(.trailing)
                            .frame(width: 80)
                            Button(state.t("gui.save", fallback: "Save")) {
                                guard let draft = ratioDraft else { return }
                                ratioDraft = nil
                                Task {
                                    await state.setSetting(key: "smart_cost_ratio", value: draft.replacingOccurrences(of: ",", with: "."))
                                }
                            }
                            .disabled(ratioDraft == nil || ratioDraft == ratio)
                        }
                    } label: {
                        VStack(alignment: .leading) {
                            Text(state.t("gui.set.ratio", fallback: "Diagnostic price multiplier"))
                            Text(state.t("gui.set.ratio_sub", fallback: "2 allows twice the fast model’s token price. 0 always starts fast."))
                                .font(.caption).foregroundStyle(.secondary)
                                .fixedSize(horizontal: false, vertical: true)
                        }
                    }
                    LabeledContent(state.t("gui.set.file", fallback: "Config file")) {
                        HStack(spacing: 8) {
                            Text(s.path).font(.caption.monospaced()).textSelection(.enabled)
                            Button {
                                state.revealInFinder(s.path)
                            } label: {
                                Image(systemName: "folder")
                            }
                            .buttonStyle(.borderless)
                            .help("Reveal in Finder")
                            Button {
                                state.copyToClipboard(s.path)
                            } label: {
                                Image(systemName: "doc.on.doc")
                            }
                            .buttonStyle(.borderless)
                            .help("Copy path")
                        }
                    }
                } header: {
                    Text(state.t("gui.set.general", fallback: "General"))
                }
            }
        }
        .formStyle(.grouped)
        .padding()
        .task { await state.loadSettings() }
    }
}
