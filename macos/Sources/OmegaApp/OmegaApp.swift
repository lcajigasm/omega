import AppKit
import OmegaKit
import SwiftUI

@main
struct OmegaApp: App {
    @StateObject private var state = AppState()

    init() {
        // Menubar-only: no Dock icon until the user opens the main window.
        if Self.menubarOnly {
            NSApplication.shared.setActivationPolicy(.accessory)
        } else {
            NSApplication.shared.setActivationPolicy(.regular)
        }
    }

    var body: some Scene {
        WindowGroup("omega") {
            RootView()
                .environmentObject(state)
                .frame(minWidth: 920, minHeight: 600)
                .background(WindowCloseGuard(state: state))
                .onAppear {
                    state.start(bridgeURL: Self.bridgeURL(), demo: Self.demo)
                    if Self.menubarOnly {
                        for w in NSApp.windows where w.canBecomeMain {
                            w.orderOut(nil)
                        }
                    } else {
                        NSApp.activate(ignoringOtherApps: true)
                    }
                }
                .onDisappear {
                    if !Self.menubarOnly {
                        state.stop()
                    }
                }
        }
        .windowToolbarStyle(.unified)
        .commands {
            CommandGroup(replacing: .newItem) {
                Button(state.t("gui.new", fallback: "New Session")) {
                    state.newSession()
                }
                .keyboardShortcut("n", modifiers: .command)
                .disabled(state.sessionRunning)
            }
            CommandMenu("Session") {
                Button(state.t("gui.stop", fallback: "Stop Session")) {
                    Task { await state.stopSession() }
                }
                .keyboardShortcut(".", modifiers: .command)
                .disabled(!state.sessionRunning)

                Toggle(state.t("gui.dry_run", fallback: "Dry Run"), isOn: $state.dryRun)
                    .keyboardShortcut("d", modifiers: [.command, .shift])

                Divider()

                Button("Refresh") {
                    Task { await state.refreshCurrentView() }
                }
                .keyboardShortcut("r", modifiers: .command)
            }
            CommandMenu("Navigate") {
                ForEach(NavItem.allCases) { item in
                    Button(state.t(item.titleKey)) {
                        state.nav = item
                    }
                    .keyboardShortcut(item.shortcutNumber, modifiers: .command)
                }
            }
        }

        Settings {
            SettingsView()
                .environmentObject(state)
                .frame(minWidth: 560, minHeight: 520)
        }

        MenuBarExtra(state.monitor.menuLabel, systemImage: menuIcon) {
            MenuBarView()
                .environmentObject(state)
        }
        .menuBarExtraStyle(.menu)
    }

    private var menuIcon: String {
        switch state.monitor.alert {
        case "critical": return "externaldrive.fill.badge.exclamationmark"
        case "low": return "externaldrive.fill.badge.minus"
        default: return "externaldrive.fill"
        }
    }

    /// `OmegaApp --menubar` keeps only the menu bar extra (no main window).
    private static var menubarOnly: Bool {
        ProcessInfo.processInfo.arguments.contains("--menubar")
    }

    private static var demo: Bool {
        ProcessInfo.processInfo.arguments.contains("--demo")
            || ProcessInfo.processInfo.environment["OMEGA_DEMO"] == "1"
    }

    /// Resolves omega-gui-bridge next to the app binary, then in repo bin/, then PATH.
    private static func bridgeURL() -> URL {
        let fm = FileManager.default
        if let env = ProcessInfo.processInfo.environment["OMEGA_BRIDGE"], !env.isEmpty {
            return URL(fileURLWithPath: env)
        }
        if let exec = Bundle.main.executableURL {
            let sibling = exec.deletingLastPathComponent().appendingPathComponent("omega-gui-bridge")
            if fm.isExecutableFile(atPath: sibling.path) {
                return sibling
            }
        }
        var dir = URL(fileURLWithPath: fm.currentDirectoryPath)
        for _ in 0..<8 {
            let candidate = dir.appendingPathComponent("bin/omega-gui-bridge")
            if fm.isExecutableFile(atPath: candidate.path) {
                return candidate
            }
            dir = dir.deletingLastPathComponent()
        }
        return URL(fileURLWithPath: "/usr/local/bin/omega-gui-bridge")
    }
}

/// Intercepts native macOS window close when a session is running and asks via NSAlert.
private struct WindowCloseGuard: NSViewRepresentable {
    let state: AppState

    func makeCoordinator() -> Coordinator { Coordinator(state: state) }

    func makeNSView(context: Context) -> NSView {
        let v = NSView()
        DispatchQueue.main.async {
            if let win = v.window, win.delegate !== context.coordinator {
                win.delegate = context.coordinator
            }
        }
        return v
    }

    func updateNSView(_ nsView: NSView, context: Context) {
        DispatchQueue.main.async {
            if let win = nsView.window, win.delegate !== context.coordinator {
                win.delegate = context.coordinator
            }
        }
    }

    @MainActor
    final class Coordinator: NSObject, NSWindowDelegate {
        let state: AppState
        init(state: AppState) { self.state = state }

        func windowShouldClose(_ sender: NSWindow) -> Bool {
            guard state.sessionRunning else { return true }
            let alert = NSAlert()
            alert.alertStyle = .warning
            alert.messageText = state.t("gui.quit_ask", fallback: "A session is running. Stop it and close omega?")
            alert.addButton(withTitle: state.t("gui.quit_no", fallback: "Keep running"))
            alert.addButton(withTitle: state.t("gui.quit_yes", fallback: "Stop and quit"))
            let response = alert.runModal()
            if response == .alertSecondButtonReturn {
                state.forceQuitSession()
                return true
            }
            return false
        }
    }
}
