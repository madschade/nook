import SwiftUI

struct ResultView: View {
    let model: BridgeModel
    let state: BridgeState
    let outcome: BridgeState.Outcome

    var body: some View {
        VStack(spacing: 24) {
            VStack(spacing: 6) {
                Text(outcome.text)
                    .font(.system(.title, design: .rounded, weight: .light))
                if state.contract != nil {
                    Text(BridgeText.signed(outcome.points))
                        .font(.system(.title3, design: .rounded))
                }
                if outcome.gameOver {
                    Text(ending).font(.system(.title3, design: .rounded))
                }
            }
            LazyVGrid(columns: [GridItem(.flexible()), GridItem(.flexible())], spacing: 20) {
                ForEach([Seat.north, .east, .south, .west], id: \.self) { seat in
                    HandText(name: seat.name, cards: state.hand(seat) ?? [])
                }
            }
            Button(outcome.gameOver ? "new game" : "next deal") { model.next() }
                .font(.system(.title3, design: .rounded))
            Spacer(minLength: 0)
        }
    }

    private var ending: String {
        let total = BridgeText.signed(outcome.total)
        if outcome.total == 0 { return "a tie" }
        return outcome.total > 0 ? "you win, \(total)" : "you lose, \(total)"
    }
}
