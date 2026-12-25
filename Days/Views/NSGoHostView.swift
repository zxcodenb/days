import SwiftUI
import DaysNSGo

struct NSGoHostView: UIViewRepresentable {
    let snapshotJSON: String
    let store: TodoStore
    @Binding var selectedDay: Date
    @Binding var displayedMonth: Date
    @Binding var showLunar: Bool
    @Binding var showFestival: Bool

    func makeCoordinator() -> Coordinator {
        Coordinator(store: store, selectedDay: $selectedDay, displayedMonth: $displayedMonth, showLunar: $showLunar, showFestival: $showFestival)
    }

    func makeUIView(context: Context) -> NSGoView {
        let view = NSGoView(frame: .zero)
        view.params = ["state": snapshotJSON]
        view.tokens = ["accent": "#4A78E8"]
        view.onError = { message in NSLog("NSGo: %@", message) }
        view.handle("action") { data, reply in
            guard let payload = data as? [String: Any] else {
                reply(nil, "Invalid action payload")
                return
            }
            let coordinator = context.coordinator
            Task { @MainActor in
                await coordinator.handle(payload) { response in
                    reply(response, nil)
                }
            }
        }
        return view
    }

    func updateUIView(_ view: NSGoView, context: Context) {
        context.coordinator.updateBindings(selectedDay: $selectedDay, displayedMonth: $displayedMonth, showLunar: $showLunar, showFestival: $showFestival)
        view.send("calendar-state", ["json": snapshotJSON])
    }

    @MainActor
    final class Coordinator {
        private let store: TodoStore
        private var selectedDay: Binding<Date>
        private var displayedMonth: Binding<Date>
        private var showLunar: Binding<Bool>
        private var showFestival: Binding<Bool>
        private let calendar = DayCalc.calendar

        init(store: TodoStore, selectedDay: Binding<Date>, displayedMonth: Binding<Date>, showLunar: Binding<Bool>, showFestival: Binding<Bool>) {
            self.store = store
            self.selectedDay = selectedDay
            self.displayedMonth = displayedMonth
            self.showLunar = showLunar
            self.showFestival = showFestival
        }

        func updateBindings(selectedDay: Binding<Date>, displayedMonth: Binding<Date>, showLunar: Binding<Bool>, showFestival: Binding<Bool>) {
            self.selectedDay = selectedDay
            self.displayedMonth = displayedMonth
            self.showLunar = showLunar
            self.showFestival = showFestival
        }

        func handle(_ payload: [String: Any], reply: @escaping (String) -> Void) async {
            let type = payload["type"] as? String ?? ""
            var message = ""

            switch type {
            case "today":
                let today = DayCalc.startOfDay(Date())
                selectedDay.wrappedValue = today
                displayedMonth.wrappedValue = DayCalc.startOfMonth(today)
            case "select-day":
                guard let seconds = number(payload["date"]) else { break }
                let day = Date(timeIntervalSince1970: seconds)
                selectedDay.wrappedValue = DayCalc.startOfDay(day)
                displayedMonth.wrappedValue = DayCalc.startOfMonth(day)
            case "shift-month":
                guard let delta = number(payload["delta"]),
                      let next = calendar.date(byAdding: .month, value: Int(delta), to: displayedMonth.wrappedValue) else { break }
                let month = DayCalc.startOfMonth(next)
                displayedMonth.wrappedValue = month
                let today = DayCalc.startOfDay(Date())
                selectedDay.wrappedValue = calendar.isDate(today, equalTo: month, toGranularity: .month) ? today : month
            case "pick-month":
                guard let year = number(payload["year"]), let month = number(payload["month"]) else { break }
                var components = calendar.dateComponents([.year, .month], from: displayedMonth.wrappedValue)
                components.year = Int(year)
                components.month = Int(month)
                if let date = calendar.date(from: components) {
                    displayedMonth.wrappedValue = DayCalc.startOfMonth(date)
                    selectedDay.wrappedValue = DayCalc.startOfMonth(date)
                }
            case "pick-year":
                guard let delta = number(payload["delta"]),
                      let date = calendar.date(byAdding: .year, value: Int(delta), to: displayedMonth.wrappedValue) else { break }
                displayedMonth.wrappedValue = DayCalc.startOfMonth(date)
                selectedDay.wrappedValue = DayCalc.startOfMonth(date)
            case "toggle":
                guard let id = payload["id"] as? String, let item = store.items.first(where: { $0.id.uuidString == id }) else { break }
                store.toggleDone(item)
            case "delete":
                guard let id = payload["id"] as? String, let item = store.items.first(where: { $0.id.uuidString == id }) else { break }
                store.delete(item)
            case "save":
                guard let title = payload["title"] as? String,
                      let seconds = number(payload["date"]) else { break }
                let wantsReminder = payload["reminder"] as? Bool ?? false
                if wantsReminder, !(await NotificationManager.shared.requestAuthorization()) {
                    message = "通知权限未开启，已关闭提醒"
                }
                let category = TodoCategory(rawValue: payload["category"] as? String ?? "life") ?? .life
                var item = TodoItem(
                    title: title,
                    note: payload["note"] as? String ?? "",
                    date: Date(timeIntervalSince1970: seconds),
                    category: category,
                    isDone: payload["done"] as? Bool ?? false,
                    hasReminder: wantsReminder && message.isEmpty
                )
                if let id = payload["id"] as? String, let uuid = UUID(uuidString: id),
                   let existing = store.items.first(where: { $0.id == uuid }) {
                    item.id = uuid
                    item.createdAt = existing.createdAt
                    store.update(item)
                } else {
                    store.add(item)
                }
            case "show-lunar":
                showLunar.wrappedValue = payload["value"] as? Bool ?? true
                UserDefaults.standard.set(showLunar.wrappedValue, forKey: "days.showLunarOnGrid")
                store.syncWidgetSnapshot(showLunar: showLunar.wrappedValue)
            case "show-festival":
                showFestival.wrappedValue = payload["value"] as? Bool ?? true
                UserDefaults.standard.set(showFestival.wrappedValue, forKey: "days.showFestivalOnGrid")
                store.syncWidgetSnapshot(showLunar: showLunar.wrappedValue, showFestival: showFestival.wrappedValue)
            default:
                break
            }

            reply(makeSnapshot(message: message))
        }

        private func makeSnapshot(message: String) -> String {
            let json = CalendarSnapshot.encodeState(
                items: store.items,
                displayedMonth: displayedMonth.wrappedValue,
                selectedDay: selectedDay.wrappedValue,
                showLunar: showLunar.wrappedValue,
                showFestival: showFestival.wrappedValue
            )
            guard let response = try? JSONSerialization.data(
                withJSONObject: ["state": json, "message": message],
                options: [.sortedKeys]
            ),
            let text = String(data: response, encoding: .utf8) else { return "{}" }
            return text
        }

        private func number(_ value: Any?) -> Double? {
            if let value = value as? Double { return value }
            if let value = value as? NSNumber { return value.doubleValue }
            return nil
        }
    }
}

enum CalendarSnapshot {
    /// 生成包含上月、当月、下月完整农历/节假日/节气信息的快照 JSON，
    /// 使台历纸页掀起翻折时底层相邻月份无需等待即刻呈现完整信息。
    static func encodeState(
        items: [TodoItem],
        displayedMonth: Date,
        selectedDay: Date,
        showLunar: Bool,
        showFestival: Bool
    ) -> String {
        let cal = DayCalc.calendar
        let month = DayCalc.startOfMonth(displayedMonth)
        var lunar: [String: String] = [:]
        var holidays: [String: String] = [:]
        var festivals: [String: String] = [:]
        var holidayBadges: [String: String] = [:]
        var lunarDetail: [String: String] = [:]

        let months = [-1, 0, 1].compactMap { cal.date(byAdding: .month, value: $0, to: month) }
        for targetMonth in months {
            for day in DayCalc.gridDays(for: targetMonth) {
                let parts = cal.dateComponents([.year, .month, .day], from: day)
                let key = String(format: "%04d-%02d-%02d", parts.year ?? 0, parts.month ?? 0, parts.day ?? 0)
                if lunar[key] != nil || holidays[key] != nil || festivals[key] != nil || holidayBadges[key] != nil { continue }
                let info = ChineseCalendar.info(on: day)
                if let value = info.lunarShort { lunar[key] = value }
                if let detail = info.detailText { lunarDetail[key] = detail }
                if let badge = info.badge { holidayBadges[key] = badge }
                if let festival = info.festivalName { festivals[key] = festival }
                if let term = info.solarTerm { holidays[key] = term }
            }
        }

        let selectedParts = cal.dateComponents([.year, .month, .day], from: selectedDay)
        let selectedKey = String(format: "%04d-%02d-%02d", selectedParts.year ?? 0, selectedParts.month ?? 0, selectedParts.day ?? 0)
        if lunarDetail[selectedKey] == nil, let detail = ChineseCalendar.info(on: selectedDay).detailText {
            lunarDetail[selectedKey] = detail
        }

        let encodedItems = items.map { item in
            [
                "id": item.id.uuidString,
                "title": item.title,
                "note": item.note,
                "date": item.date.timeIntervalSince1970,
                "category": item.category.rawValue,
                "done": item.isDone,
                "reminder": item.hasReminder
            ] as [String: Any]
        }

        let value: [String: Any] = [
            "items": encodedItems,
            "month": month.timeIntervalSince1970,
            "selectedDay": DayCalc.startOfDay(selectedDay).timeIntervalSince1970,
            "showLunar": showLunar,
            "showFestival": showFestival,
            "lunarByDay": lunar,
            "holidayByDay": holidays,
            "festivalByDay": festivals,
            "holidayBadgeByDay": holidayBadges,
            "lunarDetailByDay": lunarDetail
        ]
        guard let data = try? JSONSerialization.data(withJSONObject: value, options: [.sortedKeys]),
              let json = String(data: data, encoding: .utf8) else { return "{}" }
        return json
    }
}
