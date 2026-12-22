import SwiftUI

struct PadView: View {
    @Bindable var model: SudokuModel

    var body: some View {
        VStack(spacing: 24) {
            HStack(spacing: 0) {
                ForEach(1...9, id: \.self) { digit in
                    Button {
                        model.press(digit)
                    } label: {
                        Text(String(digit))
                            .font(.system(.title, design: .rounded, weight: .light))
                            .frame(maxWidth: .infinity, minHeight: 52)
                            .contentShape(Rectangle())
                    }
                    .foregroundStyle(model.noting ? .secondary : .primary)
                    .opacity(model.left[digit - 1] == 0 ? 0.2 : 1)
                    .accessibilityLabel("\(digit), \(model.left[digit - 1]) left")
                }
            }
            .buttonStyle(.plain)
            .disabled(model.selected == nil)

            HStack {
                Button("undo", systemImage: "arrow.uturn.backward") { model.undo() }
                    .disabled(!model.canUndo)
                Spacer()
                Button("erase", systemImage: "eraser") { model.erase() }
                    .disabled(model.selected == nil)
                Spacer()
                Toggle("notes", systemImage: "pencil", isOn: $model.noting)
                    .toggleStyle(.button)
            }
            .labelStyle(.iconOnly)
            .font(.title2)
            .padding(.horizontal, 24)
        }
    }
}
