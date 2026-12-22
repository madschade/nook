import SwiftUI

/// A hand as cards, in two rows while it is long, to keep each easy to tap.
struct HandView: View {
    let cards: [String]
    /// The cards that can be played now, or nil when it is not this hand's turn.
    let playable: Set<String>?
    let width: CGFloat
    let play: (String) -> Void

    var body: some View {
        let sorted = BridgeCard.sorted(cards)
        let first = sorted.count > 7 ? (sorted.count + 1) / 2 : sorted.count
        VStack(spacing: -width * 0.45) {
            row(Array(sorted[..<first]))
            if first < sorted.count { row(Array(sorted[first...])) }
        }
    }

    private func row(_ cards: [String]) -> some View {
        HStack(spacing: -width * 0.12) {
            ForEach(cards, id: \.self) { card in
                let live = playable?.contains(card) ?? false
                Button {
                    play(card)
                } label: {
                    CardView(id: BridgeCard.id(card), faceUp: true, width: width)
                }
                .buttonStyle(.plain)
                .allowsHitTesting(live)
                .brightness(playable != nil && !live ? -0.12 : 0)
                .opacity(playable != nil && !live ? 0.75 : 1)
            }
        }
    }
}

/// A hand as four lines of text.
struct HandText: View {
    let name: String
    let cards: [String]

    var body: some View {
        VStack(alignment: .leading, spacing: 2) {
            Caption(name)
            ForEach(BridgeCard.suits, id: \.self) { suit in
                let ranks = BridgeCard.sorted(cards).filter { $0.hasPrefix(suit) }
                    .map(BridgeText.rank).joined(separator: " ")
                HStack(spacing: 6) {
                    Text(BridgeText.symbol(suit)).foregroundStyle(BridgeText.colour(suit))
                    Text(ranks.isEmpty ? "–" : ranks)
                }
                .font(.system(.subheadline, design: .rounded))
            }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
    }
}
