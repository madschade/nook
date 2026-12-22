import SwiftUI

struct HomeView: View {
    @State private var settings = Settings()

    var body: some View {
        NavigationStack {
            VStack(alignment: .leading, spacing: 32) {
                Text("nook")
                    .font(.system(size: 48, weight: .light, design: .rounded))
                    .accessibilityAddTraits(.isHeader)
                Group {
                    NavigationLink("sudoku") { SudokuView() }
                    NavigationLink("solitaire") { SolitaireView() }
                    NavigationLink("bridge") { BridgeView() }
                }
                .font(.system(.title2, design: .rounded))
                .buttonStyle(.plain)
                Spacer()
            }
            .frame(maxWidth: .infinity, alignment: .leading)
            .padding(32)
            .screen()
            .toolbar {
                NavigationLink {
                    AllScoresView()
                } label: {
                    Label("best times", systemImage: "trophy")
                }
                NavigationLink {
                    SettingsView(settings: settings)
                } label: {
                    Label("settings", systemImage: "gearshape")
                }
            }
        }
        .preferredColorScheme(settings.appearance.scheme)
    }
}

#Preview {
    HomeView()
}
