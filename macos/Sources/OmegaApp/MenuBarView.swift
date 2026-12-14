import AppKit
import OmegaKit
import SwiftUI

struct MenuBarView: View {
    @EnvironmentObject private var state: AppState

    var body: some View {
        let mon = state.monitor
        VStack(alignment: .leading, spacing: 6) {
            if mon.freePct > 0 {
                Text(String(format: "%.0f%% free (%@ of %@)", mon.freePct, mon.freeHuman, mon.totalHuman))
                    .font(.headline)
            } else {
                Text("Disk")
                    .font(.headline)
            }
            if let hint = mon.statusHint {
                Text(hint)
                    .font(.caption)
                    .foregroundStyle(.secondary)
            }
            Divider()
            Button("Analyze…") {
                openMainWindow()
                Task { await state.startTask("analyze") }
            }
            .disabled(!state.canStart)
            Button("Quick maintenance…") {
                openMainWindow()
                Task { await state.startTask("quick") }
            }
            .disabled(!state.canStart)
            Button("Disk scanner…") {
                state.nav = .system
                openMainWindow()
            }
            Divider()
            Button("Open omega") { openMainWindow() }
            Button("Quit") {
                if state.sessionRunning {
                    openMainWindow()
                    NSApp.windows.first(where: \.canBecomeMain)?.performClose(nil)
                } else {
                    NSApplication.shared.terminate(nil)
                }
            }
            .keyboardShortcut("q")
        }
        .padding(8)
    }

    private func openMainWindow() {
        NSApp.setActivationPolicy(.regular)
        NSApp.activate(ignoringOtherApps: true)
        NSApp.windows.first(where: \.canBecomeMain)?.makeKeyAndOrderFront(nil)
    }
}
