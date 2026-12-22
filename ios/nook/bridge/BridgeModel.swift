import Foundation
import Observation
import SwiftUI

@MainActor
@Observable
final class BridgeModel {
    private(set) var state: BridgeState?
    /// What the player asked about: a call's meaning, or a hint.
    private(set) var note: (title: String, text: String)?
    var problem: String?

    private var engine: BridgeEngine?
    private var bots: Task<Void, Never>?
    private var moving = false

    func open() async {
        guard engine == nil else {
            act { _ in }
            return
        }
        do {
            let engine = try await Task.detached { try BridgeEngine() }.value
            let file = try Self.file()
            let saved = try? String(contentsOf: file, encoding: .utf8)
            do {
                try await engine.open(saved)
            } catch {
                problem = "The saved game could not be read."
                try await engine.open(nil)
            }
            self.engine = engine
            act { _ in }
        } catch {
            problem = error.localizedDescription
        }
    }

    func pause() { bots?.cancel() }

    func call(_ call: String) { act { try await $0.call(call) } }

    func play(_ card: String) {
        guard let state, state.yours, state.legal.contains(card) else { return }
        act { try await $0.play(card) }
    }

    func undo() { act { try await $0.undo() } }
    func next() { act { try await $0.next() } }
    func newGame() { act { try await $0.newGame() } }

    func explain(_ index: Int) {
        guard let engine, let made = state?.calls[index] else { return }
        Task {
            do {
                let meaning = try await engine.meaning(index)
                let title = "\(made.seat.name): \(BridgeText.plain(made.call))"
                var parts = [meaning?.shows.joined(separator: ", ") ?? "", meaning?.why ?? ""]
                if let denies = meaning?.denies, !denies.isEmpty {
                    parts.insert("Denies \(denies.joined(separator: ", "))", at: 1)
                }
                let text = parts.filter { !$0.isEmpty }.joined(separator: ". ")
                note = (title, text.isEmpty ? "No special meaning." : text)
            } catch { problem = error.localizedDescription }
        }
    }

    func hint() {
        guard let engine else { return }
        Task {
            do {
                guard let hint = try await engine.hint() else { return }
                let auction = state?.phase == .auction
                note = (
                    auction
                        ? "SAYC bids \(BridgeText.plain(hint.move))"
                        : "try the \(BridgeText.card(hint.move))",
                    hint.why
                )
            } catch { problem = error.localizedDescription }
        }
    }

    /// The player's move, then the bots' until it is the player's turn.
    private func act(_ move: @escaping @Sendable (BridgeEngine) async throws -> Void) {
        guard let engine, !moving else { return }
        bots?.cancel()
        moving = true
        bots = Task {
            do {
                defer { moving = false }
                note = nil
                try await move(engine)
                try await show(engine)
            } catch is CancellationError {
                return
            } catch {
                problem = error.localizedDescription
                return
            }
            do {
                while !Task.isCancelled, let state, !state.yours, state.phase != .done {
                    try await Task.sleep(for: .seconds(state.trickWinner != nil ? 1.1 : 0.45))
                    guard try await engine.step() else { break }
                    try await show(engine)
                }
            } catch is CancellationError {
            } catch { problem = error.localizedDescription }
        }
    }

    private func show(_ engine: BridgeEngine) async throws {
        let new = try await engine.state()
        let saved = try await engine.saved()
        try saved.write(to: Self.file(), atomically: true, encoding: .utf8)
        try Task.checkCancellation()
        withAnimation(.snappy(duration: 0.25)) { state = new }
    }

    private static func file() throws -> URL {
        try Saves.directory().appending(path: "bridge.json")
    }
}
