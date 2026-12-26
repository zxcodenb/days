import SwiftUI

struct RootView: View {
    @State private var store = TodoStore()
    @Environment(\.scenePhase) private var scenePhase
    @AppStorage("days.defaultTime") private var defaultTime = -1
    @State private var pickingTime = false
    @State private var timeDraft = Date()
    @State private var selectedDay = DayCalc.startOfDay(Date())
    @State private var displayedMonth = DayCalc.startOfMonth(Date())
    @AppStorage("days.showLunarOnGrid") private var showLunar = true
    @AppStorage("days.showFestivalOnGrid") private var showFestival = true

    var body: some View {
        NSGoHostView(
            snapshotJSON: snapshotJSON,
            store: store,
            selectedDay: $selectedDay,
            displayedMonth: $displayedMonth,
            showLunar: $showLunar,
            showFestival: $showFestival,
            pickTime: {
                let minutes = defaultTime < 0 ? 540 : defaultTime
                timeDraft = Calendar.current.date(bySettingHour: minutes / 60, minute: minutes % 60, second: 0, of: Date()) ?? Date()
                pickingTime = true
            }
        )
        .preferredColorScheme(.light)
        .task(id: scenePhase) {
            if scenePhase == .active { await NotificationManager.shared.refreshStatus() }
        }
        .sheet(isPresented: $pickingTime) {
            NavigationStack {
                VStack {
                    DatePicker("默认时间", selection: $timeDraft, displayedComponents: .hourAndMinute)
                        .datePickerStyle(.wheel)
                        .labelsHidden()
                    Button("恢复自动（今天下个整点，其他日期 09:00）") {
                        defaultTime = -1
                        pickingTime = false
                    }
                    .font(.footnote)
                }
                .navigationTitle("新待办默认时间")
                .navigationBarTitleDisplayMode(.inline)
                .toolbar {
                    ToolbarItem(placement: .cancellationAction) {
                        Button("取消") { pickingTime = false }
                    }
                    ToolbarItem(placement: .confirmationAction) {
                        Button("完成") {
                            let cal = Calendar.current
                            defaultTime = cal.component(.hour, from: timeDraft) * 60 + cal.component(.minute, from: timeDraft)
                            pickingTime = false
                        }
                    }
                }
            }
            .presentationDetents([.height(360)])
        }
    }

    private var snapshotJSON: String {
        CalendarSnapshot.encodeState(
            items: store.items,
            displayedMonth: displayedMonth,
            selectedDay: selectedDay,
            showLunar: showLunar,
            showFestival: showFestival,
            defaultTime: defaultTime
        )
    }
}
