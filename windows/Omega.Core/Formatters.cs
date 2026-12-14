using System.Globalization;

namespace Omega.Core;

public static class Formatters
{
    public static string FormatBytes(long bytes)
    {
        if (bytes < 0) bytes = 0;
        string[] units = { "B", "KB", "MB", "GB", "TB" };
        double v = bytes;
        int u = 0;
        while (v >= 1000.0 && u < units.Length - 1)
        {
            v /= 1000.0;
            u++;
        }
        return u == 0
            ? $"{bytes} B"
            : string.Format(CultureInfo.InvariantCulture, "{0:0.0} {1}", v, units[u]);
    }

    public static string FormatStats(SessionStatsDto? stats)
    {
        if (stats is null) return "";
        var parts = new List<string>();
        long total = stats.Input + stats.Output;
        if (total > 0) parts.Add($"{total} tok");
        if (stats.CostKnown && stats.Cost > 0)
            parts.Add(string.Format(CultureInfo.InvariantCulture, "${0:0.0000}", stats.Cost));
        if (stats.Seconds > 0)
            parts.Add(string.Format(CultureInfo.InvariantCulture, "{0:0.0}s", stats.Seconds));
        return string.Join(" · ", parts);
    }

    public static int DiskAlertLevel(double freePct) =>
        freePct < 5.0 ? 2 : freePct < 15.0 ? 1 : 0;

    public static string ResolveBridgePath()
    {
        var env = Environment.GetEnvironmentVariable("OMEGA_BRIDGE");
        if (!string.IsNullOrWhiteSpace(env) && File.Exists(env)) return env;

        var baseDir = AppContext.BaseDirectory;
        var sibling = Path.Combine(baseDir, "omega-gui-bridge.exe");
        if (File.Exists(sibling)) return sibling;

        var dir = new DirectoryInfo(Environment.CurrentDirectory);
        for (int i = 0; i < 6 && dir is not null; i++)
        {
            var cand = Path.Combine(dir.FullName, "bin", "omega-gui-bridge.exe");
            if (File.Exists(cand)) return cand;
            dir = dir.Parent;
        }
        return "omega-gui-bridge.exe";
    }
}
