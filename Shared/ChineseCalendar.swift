import Foundation
import LunarSwift

struct DayHoliday: Equatable {
    let name: String
    /// true 为调休补班（班），false 为法定放假（休）。
    let isWork: Bool
}

struct DayCalendarInfo: Equatable {
    var solarTerm: String?
    var lunarShort: String?
    var lunarFull: String?
    var holiday: DayHoliday?

    var badge: String? {
        guard let holiday else { return nil }
        return holiday.isWork ? "班" : "休"
    }

    /// 当天标题副行，如「农历冬月十五 · 冬至」「农历腊月初一 · 元旦 · 休」。
    var detailText: String? {
        var parts: [String] = []
        if let lunarFull { parts.append(lunarFull) }
        if let holiday {
            parts.append("\(holiday.name) · \(holiday.isWork ? "班" : "休")")
        }
        if let solarTerm, !(holiday?.name.contains(solarTerm) ?? false) {
            parts.append(solarTerm)
        }
        return parts.isEmpty ? nil : parts.joined(separator: " · ")
    }
}

/// 节假日/调休来自打包的 chinese-days.json（vsme/chinese-days，MIT）；
/// 农历与节气由 LunarSwift 离线计算。
enum ChineseCalendar {
    private struct HolidayTable: Decodable {
        let holidays: [String: String]
        let workdays: [String: String]
    }

    private static let table: HolidayTable = loadTable()
    private static var cache: [String: DayCalendarInfo] = [:]

    static func info(on day: Date) -> DayCalendarInfo {
        let cal = DayCalc.calendar
        let comps = cal.dateComponents([.year, .month, .day], from: day)
        guard let year = comps.year, let month = comps.month, let dayOfMonth = comps.day else {
            return DayCalendarInfo()
        }
        let key = String(format: "%04d-%02d-%02d", year, month, dayOfMonth)
        if let cached = cache[key] { return cached }

        var info = DayCalendarInfo()

        if let raw = table.holidays[key] {
            info.holiday = DayHoliday(name: holidayName(raw), isWork: false)
        } else if let raw = table.workdays[key] {
            info.holiday = DayHoliday(name: holidayName(raw), isWork: true)
        }

        if (1900...2100).contains(year) {
            let lunar = Solar.fromYmdHms(year: year, month: month, day: dayOfMonth).lunar
            let jieQi = lunar.jieQi
            if !jieQi.isEmpty {
                info.solarTerm = jieQi
            }
            let monthText = lunar.monthInChinese + "月"
            let dayText = lunar.dayInChinese
            info.lunarShort = dayText == "初一" ? monthText : dayText
            info.lunarFull = "农历" + monthText + dayText
        }

        cache[key] = info
        return info
    }

    private static func holidayName(_ raw: String) -> String {
        let parts = raw.split(separator: ",", maxSplits: 2).map(String.init)
        return parts.count >= 2 ? parts[1] : raw
    }

    private static func loadTable() -> HolidayTable {
        guard let url = Bundle.main.url(forResource: "chinese-days", withExtension: "json"),
              let data = try? Data(contentsOf: url),
              let decoded = try? JSONDecoder().decode(HolidayTable.self, from: data) else {
            return HolidayTable(holidays: [:], workdays: [:])
        }
        return decoded
    }
}
