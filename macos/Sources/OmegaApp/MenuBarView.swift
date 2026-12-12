import AppKit
import OmegaKit
import SwiftUI

struct MenuBarView: View {
    @EnvironmentObject private var state: AppState
    var body: some View {
        let mon = state.monitor
        VStack(alignment: .leading, spacing: 6) {
            if mon.freePct > 0 {
                Text(String(format: "%.0f%% free (%@)", mon.freePct, mon.freeHuman))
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
            Button("Analyze…") { Task { await state.startTask("analyze") } }
                .disabled(!state.canStart)
            Button("Quick maintenance…") { Task { await state.startTask("quick") } }
                .disabled(!state.canStart)
            Divider()
            Button("Open omega") {
                NSApp.setActivationPolicy(.regular)
                NSApp.activate(ignoringOtherApps: true)
                NSApp.windows.first(where: \.canBecomeMain)?.makeKeyAndOrderFront(nil)
            }
            Button("Quit") { NSApplication.shared.terminate(nil) }
        }
        .padding(8)
    }
}