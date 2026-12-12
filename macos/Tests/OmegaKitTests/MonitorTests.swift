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
}