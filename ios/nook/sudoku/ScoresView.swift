import SwiftUI

struct ScoresView: View {
    let model: SudokuModel
    @State var level: Level

    var body: some View {
        VStack(spacing: 24) {
            Picker("level", selection: $level) {
                ForEach(Level.allCases, id: \.self) { Text($0.name) }
            }
            .pickerStyle(.segmented)

            let scores = model.scores(level)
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
    NavigationStack { ScoresView(model: SudokuModel(), level: .easy) }
}
