import SwiftUI
import DaysNSGo

@main
struct DaysApp: App {
    init() {
        NSGoStart()
    }

    var body: some Scene {
        WindowGroup {
            RootView()
        }
    }
}
