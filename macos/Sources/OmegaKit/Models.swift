import Foundation

public struct Info: Decodable, Sendable {
    public var version: String
    public var os: String
    public var lang: String
    public var demo: Bool
    public var tagline: String
    public var tasks: [TaskItem]
    public var languages: [Language]
    public var provider: String
    public var ready: Bool
    public var lastRun: String?
    public var text: [String: String]
}

public struct TaskItem: Decodable, Identifiable, Sendable {
    public var id: String
    public var title: String
    public var detail: String
}

public struct Language: Decodable, Identifiable, Sendable {
    public var code: String
    public var name: String
    public var id: String { code }
}

public struct SessionInfo: Decodable, Sendable {
    public var provider: String?
    public var model: String?
    public var task: String?
    public var mode: String?

    public init(provider: String? = nil, model: String? = nil, task: String? = nil, mode: String? = nil) {
        self.provider = provider
        self.model = model
        self.task = task
        self.mode = mode
    }
}

public struct SessionStats: Decodable, Sendable {
    public var model: String?
    public var input: Int64
    public var output: Int64
    public var cost: Double
    public var costKnown: Bool
    public var seconds: Double
    public var energy_wh_estimate: Double?
    public var energy_note: String?
    public var grid_kg_per_kwh_assumption: Double?

    public init(
        model: String? = nil,
        input: Int64 = 0,
        output: Int64 = 0,
        cost: Double = 0,
        costKnown: Bool = false,
        seconds: Double = 0
    ) {
        self.model = model
        self.input = input
        self.output = output
        self.cost = cost
        self.costKnown = costKnown
        self.seconds = seconds
    }
}

public struct SessionState: Decodable, Sendable {
    public var running: Bool
    public var info: SessionInfo
    public var prompt: String?
    public var messages: [SessionMessage]
}

public struct SessionMessage: Decodable, Sendable {
    public var kind: String
    public var seq: Int?
    public var id: Int?
    public var text: String?
    public var html: String?
    public var tool: String?
    public var arg: String?
    public var command: String?
    public var reason: String?
    public var risk: String?
    public var always: Bool?
    public var failed: Bool?
    public var exitCode: Int?
    public var seconds: Double?
    public var lines: Int?
    public var mode: String?
    public var choices: [Choice]?
    public var multi: Bool?
    public var stats: SessionStats?

    public var rowID: String { "\(seq ?? 0)-\(kind)-\(id ?? 0)-\(text?.prefix(24) ?? "")" }
}

public struct Choice: Decodable, Identifiable, Sendable {
    public var id: String
    public var label: String
    public var detail: String?
    public var impact: String?
    public var risk: String?
}

public struct AppSettings: Decodable, Sendable {
    public var language: String
    public var approval: String
    public var effort: String?
    public var timeout: String
    public var catalog: Bool
    public var smartCostRatio: Double?
    public var model: String
    public var path: String
}

public struct ModelChoice: Decodable, Identifiable, Sendable {
    public var id: String
    public var label: String
    public var detail: String?
    public var badge: String?
}

public struct ProviderStatus: Decodable, Identifiable, Sendable {
    public var name: String
    public var label: String
    public var keyURL: String?
    public var local: Bool
    public var optionalKey: Bool
    public var hasKey: Bool
    public var status: String?
    public var current: Bool
    public var asksURL: Bool
    public var baseURL: String?
    public var defaultURL: String?
    public var id: String { name }
}

public struct SetupResult: Decodable, Sendable {
    public var provider: String
    public var model: String?
    public var notes: [String]?
}

public struct StepInfo: Decodable, Identifiable, Sendable {
    public var id: String
    public var name: String
    public var category: String
    public var risk: String
    public var dangerous: Bool
    public var installed: Bool
    public var skipped: Bool
    public var category_id: String?
    public var risk_id: String?
    public var command: String?
    public var available: Bool?
}

public struct RoutineStepInfo: Decodable, Identifiable, Sendable {
    public var id: String
    public var label: String
    public var risk: String?
    public var risk_id: String?
    public var here: Bool
    public var stops: Bool
    public var last_run: String?
    public var freed_text: String?
}

public struct RoutineInfo: Decodable, Identifiable, Sendable {
    public var name: String
    public var `default`: Bool
    public var steps: [RoutineStepInfo]
    public var stop_on_fail: [String]
    public var only_below_free_gb: Double
    public var days: [String]
    public var options: String?
    public var updated: String?
    public var id: String { name }
}

public struct RoutinesInfo: Decodable, Sendable {
    public var `default`: String
    public var routines: [RoutineInfo]
    public var path: String
}

public struct DiskTreeEntry: Decodable, Identifiable, Sendable {
    public var path: String
    public var name: String
    public var size: Int64
    public var trashable: Bool
    public var id: String { path }
}

public struct DiskTreeStats: Decodable, Sendable {
    public var files: Int64?
    public var dirs: Int64?
    public var skipped: Int64?
}

public struct DiskTreeReport: Decodable, Sendable {
    public var folder: String
    public var depth: Int
    public var limit: Int
    public var stats: DiskTreeStats?
    public var entries: [DiskTreeEntry]?
    public var more: Int?
}

public struct DiskTreeMoveResult: Decodable, Identifiable, Sendable {
    public var path: String
    public var detail: String
    public var ok: Bool
    public var id: String { path }
}

public struct Check: Decodable, Sendable {
    public var ok: Bool
    public var lines: [String]
}

public struct MonitorDTO: Decodable, Sendable {
    public var free_bytes: UInt64?
    public var total_bytes: UInt64?
    public var free_pct: Double?
    public var last_run: String?
    public var plan_pending: Bool?
    public var plan_actions: Int?
    public var alert: String?
}

public struct ToolInfo: Decodable, Identifiable, Sendable {
    public var id: String
    public var group: String?
    public var title: String?
    public var detail: String?
    public var command: String?
    public var arg: String?
    public var `default`: String?
}

public struct RunInfo: Decodable, Identifiable, Sendable {
    public var name: String
    public var time: String?
    public var ago: String?
    public var size: Int64?
    public var title: String?
    public var id: String { name }
}

public struct SkillsViewData: Decodable, Sendable {
    public var agents: [SkillAgent]
    public var skills: [SkillInfo]
}

public struct SkillAgent: Decodable, Identifiable, Sendable {
    public var id: String
    public var name: String
    public var installed: Bool
    public var skills: Int
    public var dirs: [String]?
}

public struct SkillPlace: Decodable, Identifiable, Sendable {
    public var location: String
    public var path: String
    public var link: Bool
    public var broken: Bool
    public var id: String { "\(location)-\(path)" }
}

public struct SkillNote: Decodable, Identifiable, Sendable {
    public var problem: Bool
    public var text: String
    public var id: String { "\(problem)-\(text)" }
}

public struct SkillInfo: Decodable, Identifiable, Sendable {
    public var name: String
    public var description: String?
    public var places: [SkillPlace]?
    public var visible: [String]?
    public var hidden: [String]?
    public var source: String?
    public var notes: [SkillNote]?
    public var problems: Int?
    public var id: String { name }
}

public struct ConfigureReport: Decodable, Sendable {
    public var tools: [ConfigureTool]
    public var disk: [ConfigureCheck]
    public var disk_text: String?
    public var free_text: String?
}

public struct ConfigureTool: Decodable, Identifiable, Sendable {
    public var id: String
    public var name: String
    public var installed: Bool
    public var pending: Int?
    public var about: String?
    public var checks: [ConfigureCheck]?
}

public struct ConfigureCheck: Decodable, Identifiable, Sendable {
    public var id: String
    public var title: String
    public var why: String?
    public var current: String?
    public var recommended: String?
    public var ok: Bool
    public var blocked: String?
}

public struct AgentsViewData: Decodable, Sendable {
    public var supported: Bool
    public var known: String?
    public var count: Int?
    public var shared: Int?
    public var memory: String?
    public var leftovers: [AgentGroup]
    public var sessions: [AgentSession]
}

public struct AgentGroup: Decodable, Identifiable, Sendable {
    public var id: String
    public var agent: String?
    public var short: String?
    public var project: String?
    public var title: String?
    public var memory: String?
    public var age: String?
}

public struct AgentSession: Decodable, Identifiable, Sendable {
    public var pid: Int
    public var agent: String?
    public var id: String?
    public var project: String?
    public var title: String?
    public var status: String?
    public var state: String?
    public var idleMin: Int?
    public var memory: String?
    public var age: String?
    public var current: Bool?
    public var service: Bool?
    public var rowID: String { "sess-\(pid)-\(id ?? "")" }
}
