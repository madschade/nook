import SwiftUI

struct SettingsView: View {
    let settings: Settings
    @State private var problem: String?

    var body: some View {
        VStack(alignment: .leading, spacing: 12) {
            Text("appearance")
                .foregroundStyle(.secondary)
            Picker("appearance", selection: appearance) {
                ForEach(Appearance.allCases, id: \.self) { Text($0.rawValue) }
            }
            .pickerStyle(.segmented)
            if let problem {
                Text(problem)
                    .foregroundStyle(.red)
            }
            Spacer()
        }
        .font(.system(.body, design: .rounded))
        .padding()
        .screen()
        .navigationTitle("settings")
        .navigationBarTitleDisplayMode(.inline)
    }

    private var appearance: Binding<Appearance> {
        Binding {
            settings.appearance
        } set: { choice in
            do {
                try settings.choose(choice)
                problem = nil
            } catch {
                problem = error.localizedDescription
            }
        }
    }
}

#Preview {
    NavigationStack { SettingsView(settings: Settings()) }
}
