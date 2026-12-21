import XCTest
@testable import Salmon

final class HealthTests: XCTestCase {
    func testServerContract() throws {
        let url = try XCTUnwrap(Bundle(for: Self.self).url(forResource: "health", withExtension: "json"))
        let result = try JSONDecoder().decode(Health.self, from: Data(contentsOf: url))
        XCTAssertEqual(result.status, "ok")
    }
}
