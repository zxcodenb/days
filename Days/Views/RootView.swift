import SwiftUI

struct RootView: View {
    @State private var store = TodoStore()
    @State private var selectedDay = DayCalc.startOfDay(Date())
    @State private var displayedMonth = DayCalc.startOfMonth(Date())
    @AppStorage("days.showLunarOnGrid") private var showLunar = true

    var body: some View {
        NSGoHostView(
            snapshotJSON: snapshotJSON,
            store: store,
            selectedDay: $selectedDay,
            displayedMonth: $displayedMonth,
            showLunar: $showLunar
        )
        .preferredColorScheme(.light)
    }

    private var snapshotJSON: String {
        CalendarSnapshot.encodeState(
            items: store.items,
            displayedMonth: displayedMonth,
            selectedDay: selectedDay,
            showLunar: showLunar
        )
    }
}
