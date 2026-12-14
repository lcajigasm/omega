import XCTest
import OmegaKit

final class MonitorTests: XCTestCase {
    func testDiskAlerts() {
        XCTAssertNil(MonitorUtil.alert(freePct: 20))
        XCTAssertEqual(MonitorUtil.alert(freePct: 14.9), .low)
        XCTAssertEqual(MonitorUtil.alert(freePct: 4), .critical)
    }

    func testMenuTitle() {
        XCTAssertEqual(MonitorUtil.menuTitle(freePct: 42, alert: nil), "42% free")
        XCTAssertTrue(MonitorUtil.menuTitle(freePct: 3, alert: "critical").hasPrefix("⚠"))
    }

    func testFormatStats() {
        let s = SessionStats(model: "gpt-5", input: 1200, output: 300, cost: 0.0125, costKnown: true, seconds: 4.2)
        let txt = MonitorUtil.formatStats(s)
        XCTAssertTrue(txt.contains("1500 tok"))
        XCTAssertTrue(txt.contains("$0.0125"))
        XCTAssertTrue(txt.contains("4.2s"))
    }

    func testDecodeDiskTreeReport() throws {
        let json = """
        {
          "folder": "/Users/test",
          "depth": 2,
          "limit": 40,
          "entries": [
            {"path": "/Users/test/Caches", "name": "Caches", "size": 1048576, "trashable": true}
          ],
          "more": 3
        }
        """
        let r = try JSONDecoder().decode(DiskTreeReport.self, from: Data(json.utf8))
        XCTAssertEqual(r.folder, "/Users/test")
        XCTAssertEqual(r.entries?.count, 1)
        XCTAssertEqual(r.entries?.first?.trashable, true)
        XCTAssertEqual(r.more, 3)
    }

    func testDecodeRoutinesInfo() throws {
        let json = """
        {
          "default": "weekly",
          "path": "/tmp/custom.toml",
          "routines": [
            {
              "name": "weekly",
              "default": true,
              "steps": [{"id": "disk", "label": "Disk", "here": true, "stops": false}],
              "stop_on_fail": [],
              "only_below_free_gb": 20.5,
              "days": ["mon", "fri"]
            }
          ]
        }
        """
        let info = try JSONDecoder().decode(RoutinesInfo.self, from: Data(json.utf8))
        XCTAssertEqual(info.default, "weekly")
        XCTAssertEqual(info.routines.first?.days, ["mon", "fri"])
        XCTAssertEqual(info.routines.first?.only_below_free_gb, 20.5)
    }
}
