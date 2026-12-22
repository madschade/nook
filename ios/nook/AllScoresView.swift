import SwiftUI

struct AllScoresView: View {
    private struct Game {
        let name: String
        let boards: [ScoreBoard]
        let selected: String
    }

    @State private var games: [Game] = []
    @State private var chosen = "sudoku"
    @State private var problem: String?

    var body: some View {
        VStack(spacing: 0) {
            Picker("game", selection: $chosen) {
                ForEach(games, id: \.name) { Text($0.name).tag($0.name) }
            }
            .pickerStyle(.segmented)
            .padding([.horizontal, .top])
            .frame(maxWidth: 520)
            if let problem { Caption(problem).padding(.top) }
            if let game = games.first(where: { $0.name == chosen }) {
                ScoresView(boards: game.boards, selected: game.selected)
                    .id(game.name)
            }
        }
        .screen()
        .navigationTitle("best times")
        .navigationBarTitleDisplayMode(.inline)
        .onAppear(perform: load)
    }

    private func load() {
        let sudoku = SudokuModel()
        let solitaire = SolitaireModel()
        sudoku.open()
        solitaire.open()
        problem = sudoku.problem ?? solitaire.problem
        games = [
            Game(name: "sudoku", boards: sudoku.boards, selected: sudoku.level.name),
            Game(
                name: "solitaire", boards: solitaire.boards,
                selected: SolitaireModel.name(drawing: solitaire.drawCount)),
        ]
    }
}

#Preview {
    NavigationStack { AllScoresView() }
}
