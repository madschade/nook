import SwiftUI

/// The line above a game: what it is, and its clock.
struct StatusRow: View {
    let name: String
    let seconds: () -> Int

    var body: some View {
        HStack {
            Text(name)
            Spacer()
            TimelineView(.periodic(from: .now, by: 1)) { _ in
                Text(seconds().asTime)
                    .monospacedDigit()
            }
        }
        .font(.system(.subheadline, design: .rounded))
        .foregroundStyle(.secondary)
    }
}

/// The line under a finished game. A place of 0 is outside the best times.
struct ResultText: View {
    let word: String
    let place: Int

    var body: some View {
        Text(text)
            .font(.system(.title, design: .rounded, weight: .light))
    }

    private var text: String {
        switch place {
        case 0: word
        case 1: "\(word), best time"
        default: "\(word), #\(place)"
        }
    }
}

extension Int {
    var asTime: String { Duration.seconds(self).formatted(.time(pattern: .minuteSecond)) }
}
