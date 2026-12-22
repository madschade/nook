import SwiftUI

enum BridgeText {
    private static let symbols = ["C": "♣", "D": "♦", "H": "♥", "S": "♠", "N": "NT"]
    private static let names = ["P": "pass", "X": "double", "XX": "redouble"]

    static func symbol(_ strain: String) -> String { symbols[strain] ?? strain }

    static func colour(_ strain: String) -> Color {
        strain == "H" || strain == "D" ? Color("CardRed") : .primary
    }

    static func plain(_ call: String) -> String {
        names[call] ?? "\(call.prefix(1))\(symbol(String(call.dropFirst())))"
    }

    static func card(_ card: String) -> String {
        "\(rank(card))\(symbol(String(card.prefix(1))))"
    }

    static func rank(_ card: String) -> String {
        card.hasSuffix("T") ? "10" : String(card.suffix(1))
    }

    static func call(_ call: String) -> Text {
        if let name = names[call] { return Text(name) }
        let strain = String(call.dropFirst())
        return Text(call.prefix(1)) + Text(symbol(strain)).foregroundStyle(colour(strain))
    }

    static func signed(_ points: Int) -> String { points > 0 ? "+\(points)" : "\(points)" }
}
