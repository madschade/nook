import SwiftUI

struct Score: Identifiable {
    let id: Int
    let seconds: Int
    let date: Date
}

struct ScoreBoard {
    let name: String
    let scores: [Score]
}

struct ScoresView: View {
    let boards: [ScoreBoard]
    @State var selected: String

    var body: some View {
        VStack(spacing: 24) {
            Picker("best times", selection: $selected) {
                ForEach(boards, id: \.name) { Text($0.name).tag($0.name) }
            }
            .pickerStyle(.segmented)

            let scores = boards.first { $0.name == selected }?.scores ?? []
            if scores.isEmpty {
                Text("no times yet")
                    .foregroundStyle(.secondary)
                    .padding(.top, 32)
            }
            ForEach(scores) { score in
                HStack(spacing: 16) {
                    Text(String(score.id))
                        .foregroundStyle(.secondary)
                        .frame(width: 28, alignment: .leading)
                    Text(score.seconds.asTime)
                    Spacer()
                    Text(score.date, format: .dateTime.day().month().year())
                        .font(.system(.subheadline, design: .rounded))
                        .foregroundStyle(.secondary)
                }
                .monospacedDigit()
                .accessibilityElement(children: .combine)
            }
            Spacer()
        }
        .font(.system(.body, design: .rounded))
        .padding()
        .frame(maxWidth: 520)
        .screen()
        .navigationTitle("best times")
        #if os(iOS)
        .navigationBarTitleDisplayMode(.inline)
        #endif
    }
}

#Preview {
    NavigationStack { 
        ScoresView(
            boards: [
                ScoreBoard(name: "easy", scores: [Score(id: 1, seconds: 272, date: .now)]),
                ScoreBoard(name: "hard", scores: []),
            ],
            selected: "easy"
        )
    }
}
