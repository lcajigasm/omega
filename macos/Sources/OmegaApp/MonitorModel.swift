import Foundation
import OmegaKit

struct MonitorSnap: Sendable {
    var freePct: Double = 0
    var freeBytes: UInt64 = 0
    var totalBytes: UInt64 = 0
    var freeHuman: String = "—"
    var totalHuman: String = "—"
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

    var usedFraction: Double {
        guard totalBytes > 0 else { return 0 }
        return max(0, min(1, 1.0 - (Double(freeBytes) / Double(totalBytes))))
    }
}

extension MonitorSnap {
    init(_ raw: MonitorDTO) {
        freePct = raw.free_pct ?? 0
        freeBytes = raw.free_bytes ?? 0
        totalBytes = raw.total_bytes ?? 0
        alert = raw.alert
        lastRun = raw.last_run
        planActions = raw.plan_actions ?? 0
        if freeBytes > 0 {
            freeHuman = ByteCountFormatter.string(fromByteCount: Int64(freeBytes), countStyle: .file)
        }
        if totalBytes > 0 {
            totalHuman = ByteCountFormatter.string(fromByteCount: Int64(totalBytes), countStyle: .file)
        }
    }
}
