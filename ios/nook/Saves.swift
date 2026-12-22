import Foundation

enum Saves {
    /// Excluded from backups, so saves never reach iCloud.
    static func directory() throws -> URL {
        var directory = URL.applicationSupportDirectory.appending(path: "saves")
        try FileManager.default.createDirectory(at: directory, withIntermediateDirectories: true)
        var values = URLResourceValues()
        values.isExcludedFromBackup = true
        try directory.setResourceValues(values)
        return directory
    }
}
