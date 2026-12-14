using System.Text.Json;
using Omega.Core;
using Xunit;

namespace Omega.Core.Tests;

public sealed class ProtocolTests
{
    [Fact]
    public void FormatBytes_Works()
    {
        Assert.Equal("512 B", Formatters.FormatBytes(512));
        Assert.Equal("1.5 MB", Formatters.FormatBytes(1_500_000));
        Assert.Equal("2.5 GB", Formatters.FormatBytes(2_500_000_000));
    }

    [Fact]
    public void FormatStats_Works()
    {
        var s = new SessionStatsDto { Input = 1200, Output = 300, Cost = 0.0125, CostKnown = true, Seconds = 4.2 };
        var txt = Formatters.FormatStats(s);
        Assert.Contains("1500 tok", txt);
        Assert.Contains("$0.0125", txt);
        Assert.Contains("4.2s", txt);
    }

    [Fact]
    public void DiskAlertLevel_Thresholds()
    {
        Assert.Equal(0, Formatters.DiskAlertLevel(25.0));
        Assert.Equal(1, Formatters.DiskAlertLevel(14.9));
        Assert.Equal(2, Formatters.DiskAlertLevel(4.9));
    }

    [Fact]
    public void Deserialize_DiskTreeReport()
    {
        const string json = """
        {
          "folder": "C:\\Users\\test",
          "depth": 2,
          "limit": 40,
          "entries": [
            {"path": "C:\\Users\\test\\AppData", "name": "AppData", "size": 2048000, "trashable": true}
          ],
          "more": 2
        }
        """;
        var r = JsonSerializer.Deserialize<DiskTreeReportDto>(json);
        Assert.NotNull(r);
        Assert.Equal("C:\\Users\\test", r!.Folder);
        Assert.Single(r.Entries!);
        Assert.True(r.Entries![0].Trashable);
        Assert.Equal(2, r.More);
    }
}
