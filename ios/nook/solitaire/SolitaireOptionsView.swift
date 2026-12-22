import SwiftUI

struct SolitaireOptionsView: View {
    @Bindable var model: SolitaireModel

    var body: some View {
        VStack(alignment: .leading, spacing: 28) {
            Picker("draw", selection: $model.drawThree) {
                Text("draw one").tag(false)
                Text("draw three").tag(true)
            }
            .pickerStyle(.segmented)
            VStack(alignment: .leading, spacing: 4) {
                Toggle("winnable deals only", isOn: $model.winnableOnly)
                Caption(
                    model.winnableOnly
                        ? "Every deal has at least one way to win."
                        : "Any deal at all. Some can't be won.")
            }
            Caption("Changes start with the next deal.")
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
}

#Preview {
    NavigationStack { SolitaireOptionsView(model: SolitaireModel()) }
}
