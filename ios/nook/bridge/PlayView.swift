import SwiftUI

struct PlayView: View {
    let model: BridgeModel
    let state: BridgeState
    let width: CGFloat

    var body: some View {
        VStack(spacing: 12) {
            if let other = Seat.allCases.first(where: { $0 != .south && state.hand($0) != nil }),
                let cards = state.hand(other)
            {
                Caption(other == state.contract?.declarer ? other.name : "\(other.name), dummy")
                hand(other, cards, width: width * 0.85)
            }
            Spacer(minLength: 0)
            trick
            Spacer(minLength: 0)
            hand(.south, state.hand(.south) ?? [], width: width)
        }
    }

    private func hand(_ seat: Seat, _ cards: [String], width: CGFloat) -> some View {
        let turn = state.yours && state.turn == seat
        return HandView(
            cards: cards, playable: turn ? Set(state.legal) : nil, width: width, play: model.play)
    }

    private var trick: some View {
        ZStack {
            ForEach(Seat.allCases, id: \.self) { seat in
                Group {
                    if let played = state.trick.first(where: { $0.seat == seat }) {
                        CardView(id: BridgeCard.id(played.card), faceUp: true, width: width * 0.9)
                            .opacity(state.trickWinner == nil || state.trickWinner == seat ? 1 : 0.5)
                            .transition(.scale.combined(with: .opacity))
                            .id(played.card)
                    } else {
                        Text(seat.name)
                            .font(.system(.footnote, design: .rounded))
                            .foregroundStyle(state.turn == seat ? Color.accentColor : .secondary)
                    }
                }
                .offset(offset(seat))
            }
        }
        .frame(height: width * 3)
    }

    private func offset(_ seat: Seat) -> CGSize {
        switch seat {
        case .north: CGSize(width: 0, height: -width * 0.8)
        case .south: CGSize(width: 0, height: width * 0.8)
        case .west: CGSize(width: -width * 1.4, height: 0)
        case .east: CGSize(width: width * 1.4, height: 0)
        }
    }
}
