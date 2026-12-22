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
                            .background(
                                model.tool == .digit(digit) ? Color.accentColor.opacity(0.32) : .clear,
                                in: RoundedRectangle(cornerRadius: 10)
                            )
                            .contentShape(Rectangle())
                    }
                    .foregroundStyle(model.noting ? .secondary : .primary)
                    .opacity(model.left[digit - 1] == 0 ? 0.2 : 1)
                    .accessibilityLabel("\(digit), \(model.left[digit - 1]) left")
                    .accessibilityAddTraits(model.tool == .digit(digit) ? .isSelected : [])
                }
            }
            .buttonStyle(.plain)
            .disabled(idle)

            HStack {
                Button("undo", systemImage: "arrow.uturn.backward") { model.undo() }
                    .disabled(!model.canUndo)
                Spacer()
                Toggle(
                    "erase", systemImage: "eraser",
                    isOn: Binding(get: { model.tool == .erase }, set: { _ in model.erase() })
                )
                .toggleStyle(.button)
                .disabled(idle)
                Spacer()
                Toggle("notes", systemImage: "pencil", isOn: $model.noting)
                    .toggleStyle(.button)
            }
            .labelStyle(.iconOnly)
            .font(.title2)
            .padding(.horizontal, 24)

            Picker("input", selection: $model.options.digitFirst) {
                Text("cell first").tag(false)
                Text("digit first").tag(true)
            }
            .pickerStyle(.segmented)
        }
    }

    private var idle: Bool { !model.options.digitFirst && model.selected == nil }
}
