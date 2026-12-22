import Observation
import SwiftUI

enum Appearance: String, CaseIterable {
    case system, light, dark

    var scheme: ColorScheme? {
        switch self {
        case .system: nil
        case .light: .light
        case .dark: .dark
        }
    }
}

/// Kept beside the saves, since UserDefaults is part of iCloud backups.
@MainActor
@Observable
final class Settings {
    private(set) var appearance: Appearance

    init() {
        let saved = try? String(contentsOf: Self.file(), encoding: .utf8)
        appearance = saved.flatMap(Appearance.init) ?? .system
    }

    func choose(_ appearance: Appearance) throws {
        self.appearance = appearance
        try appearance.rawValue.write(to: Self.file(), atomically: true, encoding: .utf8)
    }

    private static func file() throws -> URL {
        try Saves.directory().appending(path: "appearance")
    }
}
