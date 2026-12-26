import Foundation

struct CalendarDisplay: Codable, Equatable {
    enum Weekend: String, Codable { case muted, normal, blue }

    var sundayFirst = false
    var weekend: Weekend = .muted
    var hideAdjacent = false

    var weekdays: [String] {
        sundayFirst ? ["日", "一", "二", "三", "四", "五", "六"] : ["一", "二", "三", "四", "五", "六", "日"]
    }

    static var current: Self {
        let defaults = UserDefaults.standard
        return Self(sundayFirst: defaults.bool(forKey: "days.sundayFirst"),
                    weekend: Weekend(rawValue: defaults.string(forKey: "days.weekend") ?? "") ?? .muted,
                    hideAdjacent: defaults.bool(forKey: "days.hideAdjacent"))
    }
}

enum DayCalc {
    /// 周一为一周第一天。
    static var calendar: Calendar {
        var c = Calendar.current
        c.firstWeekday = 2
        return c
    }

    static func startOfDay(_ date: Date) -> Date {
        calendar.startOfDay(for: date)
    }

    static func startOfMonth(_ date: Date) -> Date {
        let c = calendar
        let comps = c.dateComponents([.year, .month], from: date)
        return c.date(from: comps) ?? date
    }

    static func daysInMonth(_ month: Date) -> [Date] {
        let c = calendar
        guard let range = c.range(of: .day, in: .month, for: month) else { return [] }
        let start = startOfMonth(month)
        return range.compactMap { c.date(byAdding: .day, value: $0 - 1, to: start) }
    }

    /// 包含首尾两周的补齐日期，表头和日期使用相同的周起始日。
    static func gridDays(for month: Date, sundayFirst: Bool = false, fixedSixRows: Bool = false) -> [Date] {
        let c = calendar
        let first = startOfMonth(month)
        let leading = (c.component(.weekday, from: first) - (sundayFirst ? 1 : 2) + 7) % 7
        let daysCount = c.range(of: .day, in: .month, for: first)?.count ?? 30
        let rows = fixedSixRows ? 6 : max(4, (leading + daysCount + 6) / 7)
        let total = rows * 7
        guard let gridStart = c.date(byAdding: .day, value: -leading, to: first) else { return [] }
        return (0..<total).compactMap { c.date(byAdding: .day, value: $0, to: gridStart) }
    }

    static func monthTitle(_ date: Date) -> String {
        DayFormatters.monthTitle.string(from: date)
    }

    static func yearNumber(_ date: Date) -> Int {
        calendar.component(.year, from: date)
    }

    static func dayTitle(_ date: Date) -> String {
        let c = calendar
        let base = DayFormatters.dayTitle.string(from: date)
        let now = Date()
        if c.isDate(date, inSameDayAs: now) { return base + " · 今天" }
        if let tomorrow = c.date(byAdding: .day, value: 1, to: c.startOfDay(for: now)),
           c.isDate(date, inSameDayAs: tomorrow) { return base + " · 明天" }
        if let yesterday = c.date(byAdding: .day, value: -1, to: c.startOfDay(for: now)),
           c.isDate(date, inSameDayAs: yesterday) { return base + " · 昨天" }
        return base
    }

    /// 选中某天新建待办时的默认时间：今天取下一个整点，其他日期取 09:00。
    static func defaultDate(for day: Date) -> Date {
        let c = calendar
        let now = Date()
        let start = c.startOfDay(for: day)
        if c.isDate(start, inSameDayAs: now) {
            let hour = c.component(.hour, from: now) + 1
            if hour < 24 {
                return c.date(bySettingHour: hour, minute: 0, second: 0, of: now) ?? now
            }
            return c.date(byAdding: .hour, value: 1, to: now) ?? now
        }
        return c.date(bySettingHour: 9, minute: 0, second: 0, of: start) ?? start
    }
}
