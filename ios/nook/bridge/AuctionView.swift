import SwiftUI

struct AuctionView: View {
    let model: BridgeModel
    let state: BridgeState

    private static let order: [Seat] = [.west, .north, .east, .south]

    var body: some View {
        let blanks = Self.order.firstIndex(of: state.dealer) ?? 0
        LazyVGrid(columns: Array(repeating: GridItem(.flexible(), spacing: 0), count: 4), spacing: 8) {
            ForEach(Self.order, id: \.self) { seat in
                Text(seat.name)
                    .font(.system(.footnote, design: .rounded))
                    .foregroundStyle(.secondary)
            }
            ForEach(0..<blanks, id: \.self) { _ in Text("") }
            ForEach(Array(state.calls.enumerated()), id: \.offset) { index, made in
                Button {
                    model.explain(index)
                } label: {
                    BridgeText.call(made.call)
                        .frame(maxWidth: .infinity, minHeight: 28)
                        .contentShape(Rectangle())
                }
                .foregroundStyle(made.call == "P" ? .secondary : .primary)
                .accessibilityLabel("\(made.seat.name), \(BridgeText.plain(made.call))")
            }
            if state.turn != nil { Text(state.yours ? "?" : "…").foregroundStyle(.secondary) }
        }
        .buttonStyle(.plain)
        .font(.system(.body, design: .rounded))
    }
}

struct BidBox: View {
    let model: BridgeModel
    let state: BridgeState
    @State private var level: Int?

    var body: some View {
        VStack(spacing: 10) {
            HStack(spacing: 6) {
                ForEach(1..<8, id: \.self) { number in
                    key(Text(String(number)), chosen: level == number) { level = number }
                        .disabled(!strains.contains { state.legal.contains("\(number)\($0)") })
                }
            }
            HStack(spacing: 6) {
                ForEach(strains, id: \.self) { strain in
                    let call = "\(level ?? 0)\(strain)"
                    key(
                        Text(BridgeText.symbol(strain))
                            .foregroundStyle(BridgeText.colour(strain))
                    ) { model.call(call) }
                    .disabled(!state.legal.contains(call))
                }
            }
            HStack(spacing: 6) {
                ForEach(["P", "X", "XX"], id: \.self) { call in
                    key(Text(BridgeText.plain(call))) { model.call(call) }
                        .disabled(!state.legal.contains(call))
                }
            }
        }
        .onChange(of: state.calls.count) { level = nil }
    }

    private let strains = ["C", "D", "H", "S", "N"]

    private func key(_ text: Text, chosen: Bool = false, press: @escaping () -> Void) -> some View {
        KeyButton(text: text, chosen: chosen, press: press)
    }
}

private struct KeyButton: View {
    let text: Text
    let chosen: Bool
    let press: () -> Void
    @Environment(\.isEnabled) private var enabled

    var body: some View {
        Button(action: press) {
            text
                .font(.system(.title3, design: .rounded))
                .frame(maxWidth: .infinity, minHeight: 44)
                .background(
                    chosen ? Color.accentColor.opacity(0.32) : .primary.opacity(0.06),
                    in: RoundedRectangle(cornerRadius: 10)
                )
                .contentShape(Rectangle())
                .opacity(enabled ? 1 : 0.3)
        }
        .buttonStyle(.plain)
    }
}
