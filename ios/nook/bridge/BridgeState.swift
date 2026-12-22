import Foundation

enum Seat: String, Decodable, CaseIterable {
    case north = "N"
    case east = "E"
    case south = "S"
    case west = "W"

    var name: String {
        switch self {
        case .north: "partner"
        case .east: "east"
        case .south: "you"
        case .west: "west"
        }
    }

    var partner: Seat {
        switch self {
        case .north: .south
        case .south: .north
        case .east: .west
        case .west: .east
        }
    }
}

struct BridgeHint: Decodable {
    let move: String
    let why: String
}

struct BridgeMeaning: Decodable {
    let display: String
    let shows: [String]
    let denies: [String]
    let why: String
}

/// `State` in `bridge/src/table.ts`.
struct BridgeState: Decodable {
    enum Phase: String, Decodable { case auction, play, done }

    struct CallMade: Decodable {
        let seat: Seat
        let call: String
    }

    struct CardPlayed: Decodable, Equatable {
        let seat: Seat
        let card: String
    }

    struct Contract: Decodable {
        let level: Int
        let denom: String
        let declarer: Seat
        let doubled: Int

        var call: String { "\(level)\(denom)" }
    }

    struct Outcome: Decodable {
        let text: String
        let points: Int
        let total: Int
        let gameOver: Bool
    }

    let phase: Phase
    let deal: Int
    let dealer: Seat
    let vulnerable: [String]
    let total: Int
    let calls: [CallMade]
    let contract: Contract?
    let turn: Seat?
    let yours: Bool
    let hands: [String: [String]]
    let legal: [String]
    let trick: [CardPlayed]
    let trickWinner: Seat?
    let tricks: [String: Int]
    let canUndo: Bool
    let outcome: Outcome?

    func hand(_ seat: Seat) -> [String]? { hands[seat.rawValue] }
}

enum BridgeCard {
    static let suits = ["S", "H", "C", "D"]
    private static let ranks = Array("A23456789TJQK")

    /// `CardView`'s number for a card such as `SA`.
    static func id(_ card: String) -> Int {
        let suit = ["C", "D", "H", "S"].firstIndex(of: String(card.prefix(1))) ?? 0
        let rank = card.last.flatMap { ranks.firstIndex(of: $0) } ?? 0
        return suit * 13 + rank
    }

    /// High to low in each suit, black and red suits alternating.
    static func sorted(_ cards: [String]) -> [String] {
        let strength = { (card: String) in (id(card) % 13 + 12) % 13 }
        return suits.flatMap { suit in
            cards.filter { $0.hasPrefix(suit) }.sorted { strength($0) > strength($1) }
        }
    }
}
