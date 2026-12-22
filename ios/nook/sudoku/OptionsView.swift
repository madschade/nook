import SwiftUI

struct OptionsView: View {
    @Bindable var model: SudokuModel

    var body: some View {
        VStack(alignment: .leading, spacing: 28) {
            VStack(alignment: .leading, spacing: 12) {
                Text("auto notes")
                Picker("auto notes", selection: $model.options.autoNotes) {
                    Text("off").tag(AutoNotes.off)
                    Text("remove").tag(AutoNotes.remove)
                    Text("add + remove").tag(AutoNotes.full)
                }
                .pickerStyle(.segmented)
                Caption(notes)
            }
            VStack(alignment: .leading, spacing: 4) {
                Toggle("highlight notes", isOn: $model.options.highlightNotes)
                Caption("Picks out notes of the selected digit.")
            }
            VStack(alignment: .leading, spacing: 4) {
                Toggle("check mistakes", isOn: $model.options.checkMistakes)
                Caption(
                    model.options.checkMistakes
                        ? "Any wrong digit turns red."
                        : "Only repeated digits turn red.")
            }
            Spacer()
        }
        .tint(.accentColor)
        .font(.system(.body, design: .rounded))
        .padding()
        .frame(maxWidth: 520)
        .screen()
        .navigationTitle("options")
        .navigationBarTitleDisplayMode(.inline)
    }

    private var notes: String {
        switch model.options.autoNotes {
        case .off: "Notes change only when you change them."
        case .remove: "Entering a digit removes the notes it rules out."
        case .full: "Every possible digit is noted and kept up to date. Replaces your notes."
        }
    }
}

#Preview {
    NavigationStack { OptionsView(model: SudokuModel()) }
}
