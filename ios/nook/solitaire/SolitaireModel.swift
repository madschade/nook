import Foundation
import Mobile
import Observation

enum Pile {
    static let stock = 0
    static let waste = 1
    static let foundations = 2..<6
    static let columns = 6..<13
    static let all = 0..<13
}

struct Card: Identifiable, Equatable {
    /// 0 to 51: clubs, diamonds, hearts, then spades, each ace to king.
    let id: Int
    let pile: Int
    let index: Int
    /// How many cards the pile has, and how many of them are face down.
    let count: Int
    let down: Int

    var faceUp: Bool { index >= down }
    var fromTop: Int { count - index }

    /// Whether the card can lead a move, with the cards on it.
    var movable: Bool { faceUp && (fromTop == 1 || Pile.columns.contains(pile)) }
}

@MainActor
@Observable
final class SolitaireModel {
    private(set) var cards: [Card] = []
    private(set) var drawCount = 1
    private(set) var canUndo = false
    private(set) var canFinish = false
    private(set) var won = false
    private(set) var place = 0
    private var savedDrawThree = false
    private var savedWinnableOnly = true
    var problem: String?

    private var game: MobileSolitaire?

    var started: Bool { !cards.isEmpty }

    var drawThree: Bool {
        get { savedDrawThree }
        set { attempt { try game?.setOptions(newValue, winnableOnly: savedWinnableOnly) } }
    }

    var winnableOnly: Bool {
        get { savedWinnableOnly }
        set { attempt { try game?.setOptions(savedDrawThree, winnableOnly: newValue) } }
    }

    static func name(drawing count: Int) -> String { count == 3 ? "draw three" : "draw one" }

    func open() {
        guard game == nil else { return }
        attempt {
            game = MobileSolitaire(try Saves.directory().path(percentEncoded: false))
            try game?.load()
        }
    }

    func run(_ running: Bool) {
        attempt {
            if running {
                game?.resume()
            } else {
                try game?.pause()
            }
        }
    }

    func seconds() -> Int { started ? game?.seconds() ?? 0 : 0 }

    func scores(drawing count: Int) -> [Score] {
        guard let game else { return [] }
        return (0..<game.scores(count)).map { index in
            Score(
                id: index + 1,
                seconds: game.scoreSeconds(count, index: index),
                date: Date(timeIntervalSince1970: TimeInterval(game.scoreDate(count, index: index)))
            )
        }
    }

    var boards: [ScoreBoard] {
        [1, 3].map { ScoreBoard(name: Self.name(drawing: $0), scores: scores(drawing: $0)) }
    }

    func start() { attempt { try game?.start() } }

    func restart() { attempt { try game?.restart() } }

    func undo() { attempt { try game?.undo() } }

    func finish() { attempt { try game?.finish() } }

    func draw() {
        guard let game, !won, game.canDraw() else { return }
        attempt { try game.draw() }
    }

    func tap(_ card: Card) {
        if card.pile == Pile.stock {
            draw()
        } else if let game, !won, card.movable {
            let target = game.target(card.pile, count: card.fromTop)
            if target >= 0 { move(card, to: target) }
        }
    }

    func canMove(_ card: Card, to pile: Int) -> Bool {
        !won && game?.canMove(card.pile, to: pile, count: card.fromTop) ?? false
    }

    func move(_ card: Card, to pile: Int) {
        attempt { try game?.move(card.pile, to: pile, count: card.fromTop) }
    }

    private func attempt(_ change: () throws -> Void) {
        do {
            try change()
        } catch {
            problem = error.localizedDescription
        }
        refresh()
    }

    private func refresh() {
        guard let game else { return }
        savedDrawThree = game.drawThree()
        savedWinnableOnly = game.winnableOnly()
        guard game.started() else { return }
        // In a fixed order, so each card keeps its view as it moves.
        cards = Pile.all.flatMap { pile in
            let count = game.count(pile)
            let down = game.down(pile)
            return (0..<count).map { index in
                Card(
                    id: game.card(pile, index: index), pile: pile, index: index,
                    count: count, down: down)
            }
        }
        .sorted { $0.id < $1.id }
        drawCount = game.drawCount()
        canUndo = game.canUndo()
        canFinish = game.canFinish()
        won = game.won()
        place = game.place()
    }
}
