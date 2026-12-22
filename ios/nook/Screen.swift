import SwiftUI

extension View {
    /// Fills the screen over the app's background.
    func screen() -> some View {
        frame(maxWidth: .infinity, maxHeight: .infinity)
            .background(Color("Background").ignoresSafeArea())
    }
}
