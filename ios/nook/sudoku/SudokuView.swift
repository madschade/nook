import SwiftUI

struct SudokuView: View {
    @State var model = SudokuModel()
    @State private var visible = false
    @Environment(\.scenePhase) private var phase

    var body: some View {
        VStack(spacing: 32) {
            if model.started {
                VStack(spacing: 12) {
                    status
                    BoardView(model: model)
                }
                if model.solved {
                    Text(result)
                        .font(.system(.title, design: .rounded, weight: .light))
                    LevelPicker(start: model.start)
                } else {
                    PadView(model: model)
                }
                Spacer(minLength: 0)
            } else {
                LevelPicker(start: model.start)
            }
        }
        .padding()
        .frame(maxWidth: 520, maxHeight: .infinity)
        .screen()
        .navigationTitle("sudoku")
        #if os(iOS)
        .navigationBarTitleDisplayMode(.inline)
        #endif
        .toolbar {
            NavigationLink {
                ScoresView(model: model, level: model.level)
            } label: {
                Label("best times", systemImage: "trophy")
            }
            NavigationLink {
                OptionsView(model: model)
            } label: {
                Label("options", systemImage: "slider.horizontal.3")
            }
            if model.started && !model.solved {
                Menu("new") {
                    ForEach(Level.allCases, id: \.self) { level in
                        Button(level.name) { model.start(level) }
                    }
                }
            }
        }
        .sensoryFeedback(.success, trigger: model.solved) { _, solved in solved }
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

    private var status: some View {
        HStack {
            Text(model.level.name)
            Spacer()
            TimelineView(.periodic(from: .now, by: 1)) { _ in
                Text(model.seconds().asTime)
                    .monospacedDigit()
            }
        }
        .font(.system(.subheadline, design: .rounded))
        .foregroundStyle(.secondary)
    }

    private var result: String {
        switch model.place {
        case 0: "solved"
        case 1: "solved, best time"
        default: "solved, #\(model.place)"
        }
    }
}

private struct LevelPicker: View {
    let start: (Level) -> Void

    var body: some View {
        HStack(spacing: 32) {
            ForEach(Level.allCases, id: \.self) { level in
                Button(level.name) { start(level) }
            }
        }
        .font(.system(.title3, design: .rounded))
        .buttonStyle(.plain)
    }
}

#Preview("levels") {
    NavigationStack { SudokuView() }
}

#Preview("playing") {
    let model = SudokuModel()
    model.open()
    model.start(.easy)
    model.selected = 40
    return NavigationStack { SudokuView(model: model) }
}
