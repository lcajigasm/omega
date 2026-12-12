import Foundation
import OmegaKit

struct MonitorSnap: Sendable {
    var freePct: Double = 0
    var freeHuman: String = "—"
    var lastRun: String?
    var planActions: Int = 0
    var alert: String?

    var statusHint: String? {
        var parts: [String] = []
        if let lastRun, !lastRun.isEmpty {
            parts.append("Last run \(lastRun)")
        }
        if planActions > 0 {
            parts.append("\(planActions) pending in plan")
        }
        if alert == DiskAlert.critical.rawValue {
            parts.append("Very low disk space")
        } else if alert == DiskAlert.low.rawValue {
            parts.append("Low disk space")
        }
        return parts.isEmpty ? nil : parts.joined(separator: " · ")
    }

    var menuLabel: String {
        MonitorUtil.menuTitle(freePct: freePct, alert: alert)
    }
}

extension MonitorSnap {
    init(_ raw: MonitorDTO) {
        freePct = raw.freePct
        alert = raw.alert
        lastRun = raw.lastRun
        planActions = raw.planActions
        if raw.freeBytes > 0 {
            freeHuman = ByteCountFormatter.string(fromByteCount: Int64(raw.freeBytes), countStyle: .file)
        }
    }
}

struct MonitorDTO: Decodable, Sendable {
    var freeBytes: UInt64 = 0
    var freePct: Double = 0
    var lastRun: String?
    var planActions: Int = 0
    var alert: String?

    enum CodingKeys: String, CodingKey {
        case freeBytes = "free_bytes"
        case freePct = "free_pct"
        case lastRun = "last_run"
        case planActions = "plan_actions"
        case alert
    }
}