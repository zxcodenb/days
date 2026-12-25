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
    /// 法定节假日正日名称（如「元旦」「除夕」「春节」「清明」「劳动节」「端午节」「中秋节」「国庆节」）。
    var festivalName: String?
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
            let solar = Solar.fromYmdHms(year: year, month: month, day: dayOfMonth)
            let lunar = solar.lunar
            let jieQi = lunar.jieQi
            if !jieQi.isEmpty {
                info.solarTerm = jieQi
            }
            info.festivalName = displayFestivalName(solar: solar, lunar: lunar, solarTerm: info.solarTerm)
            let monthText = lunar.monthInChinese + "月"
            let dayText = lunar.dayInChinese
            info.lunarShort = dayText == "初一" ? monthText : dayText
            info.lunarFull = "农历" + monthText + dayText
        }

        cache[key] = info
        return info
    }

    /// 法定节日优先于普通节日；格子宽度有限，过长节日名映射为短名。
    private static func displayFestivalName(solar: Solar, lunar: Lunar, solarTerm: String?) -> String? {
        let legalLunar: Set<String> = ["除夕", "春节", "端午节", "中秋节"]
        for name in lunar.festivals where legalLunar.contains(name) {
            return name
        }
        for name in solar.festivals {
            switch name {
            case "元旦节":
                return "元旦"
            case "劳动节", "国庆节":
                return name
            default:
                break
            }
        }
        if solarTerm == "清明" {
            return "清明"
        }
        for name in lunar.festivals {
            return festivalShortName(name)
        }
        for name in solar.festivals {
            return festivalShortName(name)
        }
        return nil
    }

    private static let festivalShortNames: [String: String] = [
        "消费者权益日": "权益日",
        "全国中小学生安全教育日": "安全教育",
        "全民国防教育日": "国防教育",
        "万圣节前夜": "万圣夜",
        "全国助残日": "助残日",
        "世界住房日": "住房日"
    ]

    private static func festivalShortName(_ name: String) -> String {
        festivalShortNames[name] ?? name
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
