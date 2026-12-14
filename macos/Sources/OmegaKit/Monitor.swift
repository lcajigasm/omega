import Foundation

/// Disk alert thresholds (aligned with Void Guard-style hints).
public enum DiskAlert: String, Sendable {
    case low
    case critical
}

public enum MonitorUtil {
    public static func alert(freePct: Double) -> DiskAlert? {
        if freePct < 5 { return .critical }
        if freePct < 15 { return .low }
        return nil
    }

    public static func menuTitle(freePct: Double, alert: String?) -> String {
        let pct = max(0, min(100, freePct))
        let base = String(format: "%.0f%% free", pct)
        guard let alert, !alert.isEmpty else { return base }
        return alert == DiskAlert.critical.rawValue ? "⚠ " + base : base
    }

    public static func formatBytes(_ bytes: Int64) -> String {
        let fmt = ByteCountFormatter()
        fmt.countStyle = .file
        return fmt.string(fromByteCount: max(0, bytes))
    }

    public static func formatStats(_ stats: SessionStats) -> String {
        var parts: [String] = []
        if stats.input > 0 || stats.output > 0 {
            parts.append("\(stats.input + stats.output) tok")
        }
        if stats.costKnown && stats.cost > 0 {
            parts.append(String(format: "$%.4f", stats.cost))
        }
        if stats.seconds > 0 {
            parts.append(String(format: "%.1fs", stats.seconds))
        }
        return parts.joined(separator: " · ")
    }
}
