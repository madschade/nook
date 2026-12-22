import Foundation
import Mobile
import Observation

enum Level: Int, CaseIterable {
    case easy, medium, hard

    var name: String { String(describing: self) }
}

struct Score: Identifiable {
    let id: Int
    let seconds: Int
    let date: Date
}

extension Int {
    var asTime: String { Duration.seconds(self).formatted(.time(pattern: .minuteSecond)) }
}

struct Cell: Identifiable {
    let id: Int
    let digit: Int
    let given: Bool
    let conflict: Bool
    let notes: [Int]

    var row: Int { id / 9 }
    var column: Int { id % 9 }

    func shares(with other: Cell) -> Bool {
        row == other.row || column == other.column
            || (row / 3 == other.row / 3 && column / 3 == other.column / 3)
    }
}

@MainActor
@Observable
final class SudokuModel {
    private(set) var cells: [Cell] = []
    private(set) var left: [Int] = []
    private(set) var canUndo = false
    private(set) var solved = false
    private(set) var level = Level.easy
    private(set) var place = 0
    var selected: Int?
    var noting = false
    var problem: String?

    private var game: MobileSudoku?

    var started: Bool { !cells.isEmpty }

    var selectedCell: Cell? { selected.map { cells[$0] } }

    func open() {
        guard game == nil else { return }
        attempt {
            game = MobileSudoku(try Saves.directory().path(percentEncoded: false))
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

    func seconds() -> Int { game?.seconds() ?? 0 }

    func scores(_ level: Level) -> [Score] {
        guard let game else { return [] }
        return (0..<game.scores(level.rawValue)).map { index in
            Score(
                id: index + 1,
                seconds: game.scoreSeconds(level.rawValue, index: index),
                date: Date(
                    timeIntervalSince1970: TimeInterval(
                        game.scoreDate(level.rawValue, index: index)))
            )
        }
    }

    func start(_ level: Level) {
        selected = nil
        noting = false
        attempt { try game?.start(level.rawValue) }
    }

    func press(_ digit: Int) {
        guard let selected else { return }
        attempt {
            if noting {
                try game?.note(selected, digit: digit)
            } else {
                try game?.enter(selected, digit: digit)
            }
        }
    }

    func erase() {
        guard let selected else { return }
        attempt { try game?.erase(selected) }
    }

    func undo() {
        attempt { try game?.undo() }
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
        guard let game, game.started() else { return }
        cells = (0..<81).map { cell in
            Cell(
                id: cell,
                digit: game.digit(cell),
                given: game.given(cell),
                conflict: game.conflict(cell),
                notes: (1...9).filter { game.noted(cell, digit: $0) }
            )
        }
        left = (1...9).map { game.left($0) }
        canUndo = game.canUndo()
        solved = game.solved()
        level = Level(rawValue: game.level()) ?? .easy
        place = game.place()
        if solved { selected = nil }
    }
}
