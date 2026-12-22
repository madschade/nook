import SwiftUI

struct CardView: View {
    let id: Int
    let faceUp: Bool
    let width: CGFloat

    nonisolated static let shape: CGFloat = 1.4

    var body: some View {
        RoundedRectangle(cornerRadius: width * 0.14)
            .fill(Color(faceUp ? "CardFront" : "CardBack"))
            .strokeBorder(.primary.opacity(0.18), lineWidth: 0.75)
            .overlay { if faceUp { face } }
            .frame(width: width, height: width * Self.shape)
            .accessibilityLabel(faceUp ? name : "face-down card")
    }

    private var suit: Int { id / 13 }
    private var rank: Int { id % 13 + 1 }

    private var face: some View {
        VStack(spacing: 0) {
            HStack(spacing: 0) {
                Text(Self.ranks[rank - 1])
                    .font(.system(size: width * 0.38, weight: .medium, design: .rounded))
                Spacer(minLength: 0)
                Image(systemName: "suit.\(Self.suits[suit]).fill")
                    .font(.system(size: width * 0.24))
            }
            .frame(height: width * 0.4)
            Spacer(minLength: 0)
            Image(systemName: "suit.\(Self.suits[suit]).fill")
                .font(.system(size: width * 0.5))
            Spacer(minLength: 0)
        }
        .padding(.horizontal, width * 0.1)
        .padding(.vertical, width * 0.05)
        .foregroundStyle(suit == 1 || suit == 2 ? Color("CardRed") : .primary)
    }

    private var name: String { "\(Self.names[rank - 1]) of \(Self.suits[suit])s" }

    static let suits = ["club", "diamond", "heart", "spade"]
    private static let ranks = [
        "A", "2", "3", "4", "5", "6", "7", "8", "9", "10", "J", "Q", "K",
    ]
    private static let names = [
        "ace", "two", "three", "four", "five", "six", "seven", "eight", "nine", "ten", "jack",
        "queen", "king",
    ]
}
