import Foundation
import Mobile
import Observation

enum Level: Int, CaseIterable {
    case easy, medium, hard

    var name: String { String(describing: self) }
}

enum AutoNotes: Int, CaseIterable {
    case off, remove, full
}

struct Options: Equatable {
    var autoNotes = AutoNotes.remove
    var checkMistakes = false
    var highlightNotes = true
    var digitFirst = false
}

enum Tool: Equatable {
    case digit(Int)
    case erase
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
    let flagged: Bool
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
    private(set) var tool: Tool?
    private var saved = Options()
    var noting = false
    var problem: String?

    private var game: MobileSudoku?

    var started: Bool { !cells.isEmpty }

    var selectedCell: Cell? { selected.map { cells[$0] } }

    var options: Options {
        get { saved }
        set {
            if newValue.digitFirst != saved.digitFirst {
                selected = nil
                tool = nil
            }
            attempt {
                try game?.setOptions(
                    newValue.autoNotes.rawValue,
                    checkMistakes: newValue.checkMistakes,
                    highlightNotes: newValue.highlightNotes,
                    digitFirst: newValue.digitFirst
                )
            }
        }
    }

    /// The digit to pick out on the board.
    var focus: Int? {
        if case .digit(let digit) = tool { return digit }
        guard let digit = selectedCell?.digit, digit != 0 else { return nil }
        return digit
    }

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
        tool = nil
        noting = false
        attempt { try game?.start(level.rawValue) }
    }

    func tap(_ cell: Int) {
        guard options.digitFirst else {
            selected = cell
            return
        }
        let held = cells[cell]
        switch tool {
        case .digit(let digit) where !held.given: put(digit, in: cell)
        case .erase: attempt { try game?.erase(cell) }
        default: if held.digit != 0 { tool = .digit(held.digit) }
        }
    }

    func press(_ digit: Int) {
        if options.digitFirst {
            tool = tool == .digit(digit) ? nil : .digit(digit)
        } else if let selected {
            put(digit, in: selected)
        }
    }

    func erase() {
        if options.digitFirst {
            tool = tool == .erase ? nil : .erase
        } else if let selected {
            attempt { try game?.erase(selected) }
        }
    }

    private func put(_ digit: Int, in cell: Int) {
        attempt {
            if noting {
                try game?.note(cell, digit: digit)
            } else {
                try game?.enter(cell, digit: digit)
            }
        }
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
        guard let game else { return }
        saved = Options(
            autoNotes: AutoNotes(rawValue: game.autoNotes()) ?? .remove,
            checkMistakes: game.checkMistakes(),
            highlightNotes: game.highlightNotes(),
            digitFirst: game.digitFirst()
        )
        guard game.started() else { return }
        cells = (0..<81).map { cell in
            Cell(
                id: cell,
                digit: game.digit(cell),
                given: game.given(cell),
                flagged: game.flagged(cell),
                notes: (1...9).filter { game.noted(cell, digit: $0) }
            )
        }
        left = (1...9).map { game.left($0) }
        canUndo = game.canUndo()
        solved = game.solved()
        level = Level(rawValue: game.level()) ?? .easy
        place = game.place()
        if solved {
            selected = nil
            tool = nil
        }
    }
}
