import AppKit
import SwiftUI

private let appState = AppState()

@main
struct OmegaApp: App {
    init() {
        // Prefer a real app activation when bundled; harmless in `swift run`.
        NSApplication.shared.setActivationPolicy(.regular)
    }

    var body: some Scene {
        WindowGroup("omega") {
            RootView()
                .environmentObject(appState)
                .frame(minWidth: 880, minHeight: 560)
                .onAppear {
                    appState.start(bridgeURL: Self.bridgeURL(), demo: Self.demo)
                    NSApp.activate(ignoringOtherApps: true)
                }
                .onDisappear {
                    appState.stop()
                }
        }
        .commands {
            CommandGroup(replacing: .newItem) {}
        }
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
            // Omega.app/Contents/MacOS/OmegaApp → Resources or MacOS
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
