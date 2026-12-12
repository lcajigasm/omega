import Foundation

/// Disk alert thresholds (aligned with Void Guard-style hints in TODO).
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
}