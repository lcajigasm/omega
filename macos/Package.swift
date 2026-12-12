// swift-tools-version: 5.9
import PackageDescription

let package = Package(
    name: "OmegaNative",
    platforms: [.macOS(.v13)],
    products: [
        .executable(name: "OmegaApp", targets: ["OmegaApp"]),
    ],
    targets: [
        .target(name: "OmegaKit", path: "Sources/OmegaKit"),
        .executableTarget(
            name: "OmegaApp",
            dependencies: ["OmegaKit"],
            path: "Sources/OmegaApp"
        ),
        .testTarget(
            name: "OmegaKitTests",
            dependencies: ["OmegaKit"],
            path: "Tests/OmegaKitTests"
        ),
    ]
)