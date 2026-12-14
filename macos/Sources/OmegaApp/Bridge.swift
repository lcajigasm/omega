import Foundation

/// Line-delimited JSON client for `omega-gui-bridge` (see internal/guirpc).
final class Bridge: @unchecked Sendable {
    private let process: Process
    private let stdin: FileHandle
    private let stdout: FileHandle
    private let queue = DispatchQueue(label: "omega.bridge")
    private var nextID = 1
    private var pending: [Int: CheckedContinuation<Data, Error>] = [:]
    private var buffer = Data()

    var onEvent: (@Sendable (String, Data) -> Void)?

    enum BridgeError: Error, LocalizedError {
        case notRunning
        case remote(String)
        case decode
        case exited(Int32)

        var errorDescription: String? {
            switch self {
            case .notRunning: return "bridge is not running"
            case .remote(let s): return s
            case .decode: return "bad bridge response"
            case .exited(let c): return "bridge exited (\(c))"
            }
        }
    }

    init(bridgeURL: URL, demo: Bool = false) throws {
        let p = Process()
        p.executableURL = bridgeURL
        p.arguments = demo ? ["--demo"] : []
        let inPipe = Pipe()
        let outPipe = Pipe()
        let errPipe = Pipe()
        p.standardInput = inPipe
        p.standardOutput = outPipe
        p.standardError = errPipe
        try p.run()
        process = p
        stdin = inPipe.fileHandleForWriting
        stdout = outPipe.fileHandleForReading

        stdout.readabilityHandler = { [weak self] handle in
            let chunk = handle.availableData
            if chunk.isEmpty {
                handle.readabilityHandler = nil
                self?.failAllPending(BridgeError.notRunning)
                return
            }
            self?.queue.async { self?.ingest(chunk) }
        }
        p.terminationHandler = { [weak self] proc in
            self?.failAllPending(BridgeError.exited(proc.terminationStatus))
        }
    }

    private func failAllPending(_ error: Error) {
        queue.async {
            for (_, cont) in self.pending {
                cont.resume(throwing: error)
            }
            self.pending.removeAll()
        }
    }

    func stop() {
        stdout.readabilityHandler = nil
        queue.sync {
            for (_, cont) in pending {
                cont.resume(throwing: BridgeError.notRunning)
            }
            pending.removeAll()
        }
        try? stdin.close()
        if process.isRunning {
            process.terminate()
        }
    }

    deinit { stop() }

    func call<T: Decodable>(_ method: String, _ args: [Any] = [], as type: T.Type = T.self) async throws -> T {
        let data = try await callRaw(method, args)
        if T.self == Empty.self {
            return Empty() as! T
        }
        if data == Data("null".utf8) {
            if let empty = Empty() as? T { return empty }
        }
        return try JSONDecoder().decode(T.self, from: data)
    }

    func callVoid(_ method: String, _ args: [Any] = []) async throws {
        _ = try await callRaw(method, args)
    }

    private func callRaw(_ method: String, _ args: [Any]) async throws -> Data {
        let params = try JSONSerialization.data(withJSONObject: args)
        let id: Int = queue.sync {
            defer { nextID += 1 }
            return nextID
        }
        var obj: [String: Any] = [
            "kind": "req",
            "id": id,
            "method": method,
        ]
        obj["params"] = try JSONSerialization.jsonObject(with: params)
        let line = try JSONSerialization.data(withJSONObject: obj) + Data([0x0A])
        return try await withCheckedThrowingContinuation { cont in
            queue.async {
                guard self.process.isRunning else {
                    cont.resume(throwing: BridgeError.notRunning)
                    return
                }
                self.pending[id] = cont
                do {
                    try self.stdin.write(contentsOf: line)
                } catch {
                    self.pending.removeValue(forKey: id)
                    cont.resume(throwing: error)
                }
            }
        }
    }

    private func ingest(_ chunk: Data) {
        buffer.append(chunk)
        while let nl = buffer.firstIndex(of: 0x0A) {
            let line = buffer.subdata(in: buffer.startIndex..<nl)
            buffer.removeSubrange(buffer.startIndex...nl)
            handleLine(line)
        }
    }

    private func handleLine(_ line: Data) {
        guard let obj = try? JSONSerialization.jsonObject(with: line) as? [String: Any],
              let kind = obj["kind"] as? String else { return }
        switch kind {
        case "res":
            guard let id = obj["id"] as? Int,
                  let cont = pending.removeValue(forKey: id) else { return }
            if let err = obj["error"] as? String, !err.isEmpty {
                cont.resume(throwing: BridgeError.remote(err))
                return
            }
            let result: Data
            if let r = obj["result"] {
                result = (try? JSONSerialization.data(withJSONObject: r, options: [.fragmentsAllowed])) ?? Data("null".utf8)
            } else {
                result = Data("null".utf8)
            }
            cont.resume(returning: result)
        case "event":
            let name = obj["name"] as? String ?? ""
            let data: Data
            if let d = obj["data"] {
                data = (try? JSONSerialization.data(withJSONObject: d, options: [.fragmentsAllowed])) ?? Data()
            } else {
                data = Data()
            }
            onEvent?(name, data)
        default:
            break
        }
    }
}

struct Empty: Decodable {}
