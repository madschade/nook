import SwiftUI

struct SolitaireView: View {
    @State var model = SolitaireModel()
    @State private var visible = false
    @Environment(\.scenePhase) private var phase

    var body: some View {
        VStack(spacing: 12) {
            StatusRow(
                name: SolitaireModel.name(drawing: model.drawCount), seconds: model.seconds)
            TableView(model: model)
            HStack(spacing: 32) {
                if model.won {
                    ResultText(word: "won", place: model.place)
                    Button("new deal") { animate(model.start) }
                } else {
                    Button("undo", systemImage: "arrow.uturn.backward") { animate(model.undo) }
                        .labelStyle(.iconOnly)
                        .font(.title2)
                        .disabled(!model.canUndo)
                    if model.canFinish {
                        Button("finish") { animate(model.finish) }
                    }
                }
            }
            .font(.system(.title3, design: .rounded))
            .frame(minHeight: 44)
        }
        .padding(.horizontal, 10)
        .padding(.vertical)
        .frame(maxWidth: 620)
        .screen()
        .navigationTitle("solitaire")
        .navigationBarTitleDisplayMode(.inline)
        .toolbar {
            NavigationLink {
                ScoresView(
                    boards: [1, 3].map {
                        ScoreBoard(
                            name: SolitaireModel.name(drawing: $0),
                            scores: model.scores(drawing: $0))
                    },
                    selected: SolitaireModel.name(drawing: model.drawCount)
                )
            } label: {
                Label("best times", systemImage: "trophy")
            }
            NavigationLink {
                SolitaireOptionsView(model: model)
            } label: {
                Label("options", systemImage: "slider.horizontal.3")
            }
            Menu("new") {
                Button("new deal") { animate(model.start) }
                Button("restart this deal") { animate(model.restart) }
                    .disabled(!model.canUndo || model.won)
            }
        }
        .sensoryFeedback(.success, trigger: model.won) { _, won in won }
        .onAppear {
            model.open()
            visible = true
        }
        .onDisappear { visible = false }
        .onChange(of: visible && phase == .active) { _, running in model.run(running) }
        .alert(
            "something went wrong",
            isPresented: Binding(get: { model.problem != nil }, set: { _ in model.problem = nil })
        ) {
        } message: {
            Text(model.problem ?? "")
        }
    }

    private func animate(_ change: () -> Void) {
        withAnimation(.snappy(duration: 0.3), change)
    }
}

#Preview {
    NavigationStack { SolitaireView() }
}
