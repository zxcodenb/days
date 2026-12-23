import SwiftUI

enum AppTab: String, CaseIterable, Identifiable {
    case list, calendar, settings

    var id: String { rawValue }

    var title: String {
        switch self {
        case .calendar: return "日历"
        case .list: return "清单"
        case .settings: return "设置"
        }
    }

    var icon: String {
        switch self {
        case .calendar: return "calendar"
        case .list: return "checklist"
        case .settings: return "gearshape"
        }
    }
}

enum EditorRoute: Identifiable, Hashable {
    case new(defaultDate: Date)
    case edit(TodoItem)

    var id: String {
        switch self {
        case .new(let date): return "new-\(date.timeIntervalSince1970)"
        case .edit(let item): return item.id.uuidString
        }
    }
}

struct RootView: View {
    @State private var store = TodoStore()
    @State private var tab: AppTab = .calendar
    @State private var selectedDay: Date = DayCalc.startOfDay(Date())
    @State private var displayedMonth: Date = DayCalc.startOfMonth(Date())
    @State private var route: EditorRoute?

    var body: some View {
        ZStack(alignment: .bottom) {
            PageBackground()

            Group {
                switch tab {
                case .calendar:
                    CalendarHomeView(
                        selectedDay: $selectedDay,
                        displayedMonth: $displayedMonth,
                        openEditor: { route = $0 }
                    )
                case .list:
                    AllItemsView(
                        openEditor: { route = $0 },
                        goToDay: { day in
                            selectedDay = day
                            displayedMonth = DayCalc.startOfMonth(day)
                            withAnimation(.snappy(duration: 0.2)) { tab = .calendar }
                        }
                    )
                case .settings:
                    SettingsView()
                }
            }
            .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .top)

            FloatingTabBar(tab: $tab, onAdd: { route = .new(defaultDate: defaultNewDate()) })
        }
        .environment(store)
        .preferredColorScheme(.light)
        .sheet(item: $route) { route in
            Group {
                switch route {
                case .new(let date):
                    ItemEditorView(item: nil, defaultDate: date)
                case .edit(let item):
                    ItemEditorView(item: item, defaultDate: item.date)
                }
            }
            .environment(store)
        }
    }

    private func defaultNewDate() -> Date {
        if tab == .calendar {
            return DayCalc.defaultDate(for: selectedDay)
        }
        return DayCalc.defaultDate(for: DayCalc.startOfDay(Date()))
    }
}
