import AppKit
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
                .frame(minWidth: 880, minHeight: 560)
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
        .commands {
            CommandGroup(replacing: .newItem) {}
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
            let macOS = exec.deletingLastPathComponent()
            let inMacOS = macOS.appendingPathComponent("omega-gui-bridge")
            if fm.isExecutableFile(atPath: inMacOS.path) {
                return inMacOS
            }
        }
        // Dev: walk up from cwd looking for bin/omega-gui-bridge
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
