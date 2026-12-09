import Foundation

struct Info: Decodable, Sendable {
    var version: String
    var os: String
    var lang: String
    var demo: Bool
    var tagline: String
    var tasks: [TaskItem]
    var languages: [Language]
    var provider: String
    var ready: Bool
    var lastRun: String?
    var text: [String: String]
}

struct TaskItem: Decodable, Identifiable, Sendable {
    var id: String
    var title: String
    var detail: String
}

struct Language: Decodable, Identifiable, Sendable {
    var code: String
    var name: String
    var id: String { code }
}

struct SessionInfo: Decodable, Sendable {
    var provider: String?
    var model: String?
    var task: String?
    var mode: String?
}

struct SessionState: Decodable, Sendable {
    var running: Bool
    var info: SessionInfo
    var prompt: String?
    var messages: [SessionMessage]
}

struct SessionMessage: Decodable, Sendable {
    var kind: String
    var seq: Int?
    var id: Int?
    var text: String?
    var html: String?
    var tool: String?
    var arg: String?
    var command: String?
    var reason: String?
    var risk: String?
    var always: Bool?
    var failed: Bool?
    var exitCode: Int?
    var seconds: Double?
    var lines: Int?
    var mode: String?
    var choices: [Choice]?
    var multi: Bool?

    var rowID: String { "\(seq ?? 0)-\(kind)-\(id ?? 0)-\(text ?? "")" }
}

struct Choice: Decodable, Identifiable, Sendable {
    var id: String
    var label: String
    var detail: String?
    var impact: String?
    var risk: String?
}

struct Settings: Decodable, Sendable {
    var language: String
    var approval: String
    var effort: String?
    var timeout: String
    var catalog: Bool
    var model: String
    var path: String
}

struct ProviderStatus: Decodable, Identifiable, Sendable {
    var name: String
    var label: String
    var keyURL: String?
    var local: Bool
    var optionalKey: Bool
    var hasKey: Bool
    var status: String?
    var current: Bool
    var asksURL: Bool
    var baseURL: String?
    var defaultURL: String?
    var id: String { name }
}

struct SetupResult: Decodable, Sendable {
    var provider: String
    var model: String?
    var notes: [String]?
}

struct StepInfo: Decodable, Identifiable, Sendable {
    var id: String
    var name: String
    var category: String
    var risk: String
    var dangerous: Bool
    var installed: Bool
    var skipped: Bool
    var category_id: String?
    var risk_id: String?
    var command: String?
    var available: Bool?
}

struct Check: Decodable, Sendable {
    var ok: Bool
    var lines: [String]
}

struct ToolInfo: Decodable, Identifiable, Sendable {
    var id: String
    var group: String?
    var title: String?
    var detail: String?
    var command: String?
    var arg: String?
    var `default`: String?
}

struct RunInfo: Decodable, Identifiable, Sendable {
    var name: String
    var time: String?
    var ago: String?
    var size: Int64?
    var title: String?
    var id: String { name }
}

struct SkillsViewData: Decodable, Sendable {
    var agents: [SkillAgent]
    var skills: [SkillInfo]
}

struct SkillAgent: Decodable, Identifiable, Sendable {
    var id: String
    var name: String
    var installed: Bool
    var skills: Int
    var dirs: [String]?
}

struct SkillInfo: Decodable, Identifiable, Sendable {
    var name: String
    var description: String?
    var visible: [String]?
    var problems: Int?
    var id: String { name }
}

struct ConfigureReport: Decodable, Sendable {
    var tools: [ConfigureTool]
    var disk: [ConfigureCheck]
    var disk_text: String?
    var free_text: String?
}

struct ConfigureTool: Decodable, Identifiable, Sendable {
    var id: String
    var name: String
    var installed: Bool
    var pending: Int?
    var about: String?
    var checks: [ConfigureCheck]?
}

struct ConfigureCheck: Decodable, Identifiable, Sendable {
    var id: String
    var title: String
    var why: String?
    var current: String?
    var recommended: String?
    var ok: Bool
    var blocked: String?
}

struct AgentsViewData: Decodable, Sendable {
    var supported: Bool
    var known: String?
    var count: Int?
    var shared: Int?
    var memory: String?
    var leftovers: [AgentGroup]
    var sessions: [AgentSession]
}

struct AgentGroup: Decodable, Identifiable, Sendable {
    var id: String
    var agent: String?
    var title: String?
    var memory: String?
    var age: String?
}

struct AgentSession: Decodable, Sendable {
    var pid: Int
    var agent: String?
    var id: String?
    var title: String?
    var status: String?
    var rowID: String { "sess-\(pid)-\(id ?? "")" }
}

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
        case .history: return "clock"
        case .tools: return "wrench.and.screwdriver"
        case .skills: return "sparkles"
        case .configure: return "slider.horizontal.3"
        case .agents: return "cpu"
        case .system: return "stethoscope"
        case .settings: return "gearshape"
        }
    }
}
