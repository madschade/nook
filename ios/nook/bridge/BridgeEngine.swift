import Foundation
import JavaScriptCore

struct BridgeError: LocalizedError {
    let errorDescription: String?
}

/// `solo.js`, off the main thread: a bid can take a moment.
actor BridgeEngine {
    private let bridge: JSValue
    private let context: JSContext

    init() throws {
        guard let context = JSContext(),
            let url = Bundle.main.url(forResource: "solo", withExtension: "js")
        else { throw BridgeError(errorDescription: "The bridge game is missing.") }
        context.evaluateScript(try String(contentsOf: url, encoding: .utf8))
        guard let bridge = context.objectForKeyedSubscript("bridge"), bridge.isObject else {
            throw BridgeError(errorDescription: context.exception?.toString() ?? "No bridge game.")
        }
        self.context = context
        self.bridge = bridge
    }

    func open(_ saved: String?) throws { try run("open", saved ?? NSNull()) }
    func saved() throws -> String { try run("saved").toString() }
    func state() throws -> BridgeState { try decode("state") }
    func hint() throws -> BridgeHint? { try decode("hint") }
    func meaning(_ call: Int) throws -> BridgeMeaning? { try decode("meaning", call) }
    func step() throws -> Bool { try run("step").toBool() }
    func call(_ call: String) throws { try run("call", call) }
    func play(_ card: String) throws { try run("play", card) }
    func undo() throws { try run("undo") }
    func next() throws { try run("next") }
    func newGame() throws { try run("newGame") }

    private func decode<T: Decodable>(_ name: String, _ arguments: Any...) throws -> T {
        let text = try invoke(name, arguments).toString() ?? ""
        return try JSONDecoder().decode(T.self, from: Data(text.utf8))
    }

    @discardableResult
    private func run(_ name: String, _ arguments: Any...) throws -> JSValue {
        try invoke(name, arguments)
    }

    private func invoke(_ name: String, _ arguments: [Any]) throws -> JSValue {
        context.exception = nil
        let result = bridge.invokeMethod(name, withArguments: arguments)
        if let exception = context.exception {
            throw BridgeError(errorDescription: exception.toString())
        }
        guard let result else { throw BridgeError(errorDescription: "\(name) gave nothing.") }
        return result
    }
}
