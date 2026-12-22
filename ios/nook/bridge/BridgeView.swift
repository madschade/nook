import SwiftUI

struct BridgeView: View {
    @State private var model = BridgeModel()

    var body: some View {
        GeometryReader { space in
            let width = min(space.size.width / 6.6, (space.size.height - 250) / 7.4, 64)
            VStack(spacing: 16) {
                if let state = model.state {
                    header(state)
                    switch state.phase {
                    case .auction:
                        ScrollView { AuctionView(model: model, state: state) }
                        note
                        BidBox(model: model, state: state)
                        HandView(
                            cards: state.hand(.south) ?? [], playable: nil, width: width,
                            play: { _ in })
                    case .play:
                        PlayView(model: model, state: state, width: width)
                        note
                    case .done:
                        if let outcome = state.outcome {
                            ScrollView { ResultView(model: model, state: state, outcome: outcome) }
                        }
                    }
                    if state.phase != .done { controls(state) }
                } else {
                    ProgressView().frame(maxWidth: .infinity, maxHeight: .infinity)
                }
            }
            .frame(maxWidth: .infinity)
        }
        .padding(.horizontal, 12)
        .padding(.vertical)
        .frame(maxWidth: 520)
        .screen()
        .navigationTitle("bridge")
        .navigationBarTitleDisplayMode(.inline)
        .toolbar {
            Menu("new") {
                Button("new game") { model.newGame() }
            }
        }
        .task { await model.open() }
        .onDisappear { model.pause() }
        .alert(
            "something went wrong",
            isPresented: Binding(get: { model.problem != nil }, set: { _ in model.problem = nil })
        ) {
        } message: {
            Text(model.problem ?? "")
        }
    }

    private func header(_ state: BridgeState) -> some View {
        VStack(spacing: 4) {
            HStack {
                Text("deal \(state.deal) of 4")
                Spacer()
                Text("score \(BridgeText.signed(state.outcome?.total ?? state.total))")
            }
            HStack {
                if let contract = state.contract {
                    BridgeText.call(contract.call)
                        + Text(["", " doubled", " redoubled"][contract.doubled])
                        + Text(" by \(contract.declarer.name)")
                } else {
                    Text(vulnerable(state))
                }
                Spacer()
                if state.contract != nil {
                    Text("us \(state.tricks["NS"] ?? 0), them \(state.tricks["EW"] ?? 0)")
                }
            }
        }
        .font(.system(.subheadline, design: .rounded))
        .foregroundStyle(.secondary)
        .monospacedDigit()
    }

    private func vulnerable(_ state: BridgeState) -> String {
        switch state.vulnerable {
        case ["NS"]: "you are vulnerable"
        case ["EW"]: "they are vulnerable"
        case []: "no one vulnerable"
        default: "everyone vulnerable"
        }
    }

    @ViewBuilder
    private var note: some View {
        if let note = model.note {
            VStack(alignment: .leading, spacing: 2) {
                Text(note.title).font(.system(.subheadline, design: .rounded, weight: .medium))
                if !note.text.isEmpty { Caption(note.text) }
            }
            .frame(maxWidth: .infinity, alignment: .leading)
        }
    }

    private func controls(_ state: BridgeState) -> some View {
        HStack {
            Button("undo", systemImage: "arrow.uturn.backward") { model.undo() }
                .disabled(!state.canUndo)
            Spacer()
            Button("hint", systemImage: "lightbulb") { model.hint() }
                .disabled(!state.yours)
        }
        .labelStyle(.iconOnly)
        .font(.title2)
        .padding(.horizontal, 24)
    }
}

#Preview {
    NavigationStack { BridgeView() }
}
