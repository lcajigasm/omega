import Foundation
import OmegaKit
import SwiftUI

enum NavItem: String, CaseIterable, Identifiable {
    case home, session, history, tools, skills, configure, agents, system, settings

    var id: String { rawValue }

    var titleKey: String {
        switch self {
        case .home: return "gui.nav.home"
        case .session: return "gui.nav.session"
        case .history: return "gui.nav.history"
        case .tools: return "gui.nav.tools"
        case .skills: return "gui.nav.skills"
        case .configure: return "gui.nav.configure"
        case .agents: return "gui.nav.agents"
        case .system: return "gui.nav.system"
        case .settings: return "gui.nav.settings"
        }
    }

    var systemImage: String {
        switch self {
        case .home: return "house"
        case .session: return "text.bubble"
        case .history: return "clock.arrow.circlepath"
        case .tools: return "wrench.and.screwdriver"
        case .skills: return "sparkles"
        case .configure: return "slider.horizontal.3"
        case .agents: return "cpu"
        case .system: return "stethoscope"
        case .settings: return "gearshape"
        }
    }

    var shortcutNumber: KeyEquivalent {
        switch self {
        case .home: return "1"
        case .session: return "2"
        case .history: return "3"
        case .tools: return "4"
        case .skills: return "5"
        case .configure: return "6"
        case .agents: return "7"
        case .system: return "8"
        case .settings: return "9"
        }
    }

    static let workspaceItems: [NavItem] = [.home, .session, .history]
    static let maintenanceItems: [NavItem] = [.tools, .skills, .configure, .agents]
    static let systemItems: [NavItem] = [.system, .settings]
}

enum TaskSymbol {
    static func icon(for id: String) -> String {
        switch id {
        case "full": return "wand.and.stars"
        case "ultra": return "bolt.shield"
        case "quick": return "hare"
        case "update": return "arrow.down.circle"
        case "clean": return "trash"
        case "analyze": return "magnifyingglass.circle"
        case "health": return "heart.text.square"
        case "fix": return "bandage"
        case "tune": return "dial.medium"
        case "dev": return "hammer"
        case "mac": return "macbook"
        case "docker": return "shippingbox"
        default: return "play.circle"
        }
    }
}
