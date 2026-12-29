import Foundation
import Security
import SwiftUI
import WidgetKit

struct WidgetDaySummary: Codable, Equatable {
    let category: String
    let total: Int
    let done: Int

    var isAllDone: Bool { total > 0 && done == total }
}

struct WidgetTodoPreview: Codable, Equatable, Identifiable {
    let id: String
    let title: String
    let category: String
    let timeText: String
    let done: Bool
}

struct WidgetSnapshot: Codable, Equatable {
    var showLunar: Bool = true
    var showFestival: Bool = true
    var display: CalendarDisplay
    var daySummaries: [String: WidgetDaySummary] = [:]
    var todayItems: [WidgetTodoPreview] = []

    init(showLunar: Bool = true, showFestival: Bool = true, display: CalendarDisplay = CalendarDisplay(), daySummaries: [String: WidgetDaySummary] = [:], todayItems: [WidgetTodoPreview] = []) {
        self.display = display
        self.showLunar = showLunar
        self.showFestival = showFestival
        self.daySummaries = daySummaries
        self.todayItems = todayItems
    }

    init(from decoder: Decoder) throws {
        let container = try decoder.container(keyedBy: CodingKeys.self)
        showLunar = try container.decodeIfPresent(Bool.self, forKey: .showLunar) ?? true
        showFestival = try container.decodeIfPresent(Bool.self, forKey: .showFestival) ?? true
        display = try container.decodeIfPresent(CalendarDisplay.self, forKey: .display) ?? CalendarDisplay()
        daySummaries = try container.decodeIfPresent([String: WidgetDaySummary].self, forKey: .daySummaries) ?? [:]
        todayItems = try container.decodeIfPresent([WidgetTodoPreview].self, forKey: .todayItems) ?? []
    }
}

/// 通过同 Team 的共享 Keychain 访问组在主 App 与桌面小组件之间同步精简日历待办摘要，
/// 无需额外 App Groups 能力即可在个人签名真机上实时显示立体待办方牌与农历开关。
enum WidgetSync {
    private static let service = "com.chmod777.days.widget"
    private static let account = "snapshot.v1"
    private static let accessGroup = "3J48F3D772.com.chmod777.days.shared"
    private static let monthOffsetKey = "days.widget.monthOffset.v1"
    private static let monthAnchorKey = "days.widget.monthAnchor.v1"

    static func dayKey(for date: Date) -> String {
        let comps = DayCalc.calendar.dateComponents([.year, .month, .day], from: date)
        return String(format: "%04d-%02d-%02d", comps.year ?? 0, comps.month ?? 0, comps.day ?? 0)
    }

    private static func monthKey(for date: Date) -> String {
        let comps = DayCalc.calendar.dateComponents([.year, .month], from: date)
        return String(format: "%04d-%02d", comps.year ?? 0, comps.month ?? 0)
    }

    static func loadMonthOffset(referenceDate: Date = Date()) -> Int {
        let defaults = UserDefaults.standard
        let currentAnchor = monthKey(for: referenceDate)
        guard defaults.string(forKey: monthAnchorKey) == currentAnchor else {
            return 0
        }
        return defaults.integer(forKey: monthOffsetKey)
    }

    static func shiftMonthOffset(by delta: Int, referenceDate: Date = Date()) {
        let defaults = UserDefaults.standard
        let currentAnchor = monthKey(for: referenceDate)
        let current = loadMonthOffset(referenceDate: referenceDate)
        let next = min(max(current + delta, -60), 60)
        defaults.set(currentAnchor, forKey: monthAnchorKey)
        defaults.set(next, forKey: monthOffsetKey)
    }

    static func resetMonthOffset(referenceDate: Date = Date()) {
        let defaults = UserDefaults.standard
        defaults.set(monthKey(for: referenceDate), forKey: monthAnchorKey)
        defaults.set(0, forKey: monthOffsetKey)
    }

    static func save(_ snapshot: WidgetSnapshot) {
        guard let data = try? JSONEncoder().encode(snapshot) else { return }
        let query: [String: Any] = [
            kSecClass as String: kSecClassGenericPassword,
            kSecAttrService as String: service,
            kSecAttrAccount as String: account,
            kSecAttrAccessGroup as String: accessGroup
        ]
        let attributes: [String: Any] = [
            kSecValueData as String: data,
            kSecAttrAccessible as String: kSecAttrAccessibleAfterFirstUnlock
        ]
        let status = SecItemUpdate(query as CFDictionary, attributes as CFDictionary)
        if status == errSecItemNotFound {
            var addQuery = query
            addQuery[kSecValueData as String] = data
            addQuery[kSecAttrAccessible as String] = kSecAttrAccessibleAfterFirstUnlock
            SecItemAdd(addQuery as CFDictionary, nil)
        }
        WidgetCenter.shared.reloadTimelines(ofKind: "DaysCalendarWidget")
    }

    static func load() -> WidgetSnapshot {
        let query: [String: Any] = [
            kSecClass as String: kSecClassGenericPassword,
            kSecAttrService as String: service,
            kSecAttrAccount as String: account,
            kSecAttrAccessGroup as String: accessGroup,
            kSecReturnData as String: true,
            kSecMatchLimit as String: kSecMatchLimitOne
        ]
        var result: AnyObject?
        let status = SecItemCopyMatching(query as CFDictionary, &result)
        guard status == errSecSuccess,
              let data = result as? Data,
              let decoded = try? JSONDecoder().decode(WidgetSnapshot.self, from: data) else {
            return WidgetSnapshot()
        }
        return decoded
    }
}

/// 与主 App（DaysNSGo/app_state.go）完全一致的分类渐变色、SF Symbols 图标和物理倾角。
enum WidgetCategoryStyle {
    static func gradient(for category: String) -> [Color] {
        switch category {
        case "netease":
            return [Color(hex: 0xff5361), Color(hex: 0xe51d39)]
        case "spotify":
            return [Color(hex: 0x30dc78), Color(hex: 0x12a755)]
        case "icloud":
            return [Color(hex: 0x55cafa), Color(hex: 0x2079ed)]
        case "bilibili":
            return [Color(hex: 0xff92b4), Color(hex: 0xf05a89)]
        case "work":
            return [Color(hex: 0x4f8eff), Color(hex: 0x245ce6)]
        case "life":
            return [Color(hex: 0xffa347), Color(hex: 0xee6c1f)]
        case "study":
            return [Color(hex: 0x9974ff), Color(hex: 0x6742e2)]
        case "sport":
            return [Color(hex: 0x34d38a), Color(hex: 0x159d60)]
        case "health":
            return [Color(hex: 0xff6b86), Color(hex: 0xe13554)]
        default:
            return [Color(hex: 0x3b3f47), Color(hex: 0x181a1f)]
        }
    }

    static func shadowColor(for category: String) -> Color {
        switch category {
        case "work": return Color(hex: 0x245ce6)
        case "life": return Color(hex: 0xee6c1f)
        case "study": return Color(hex: 0x6742e2)
        case "sport": return Color(hex: 0x159d60)
        case "health": return Color(hex: 0xe13554)
        default: return Color(hex: 0x181a1f)
        }
    }

    static func symbolName(for category: String) -> String {
        switch category {
        case "netease", "spotify": return "music.note"
        case "icloud": return "icloud.fill"
        case "netflix", "bilibili": return "play.tv.fill"
        case "work": return "briefcase.fill"
        case "life": return "house.fill"
        case "study": return "book.closed.fill"
        case "sport": return "figure.run"
        case "health": return "heart.fill"
        case "other": return "star.fill"
        default: return "creditcard.fill"
        }
    }

    /// 复刻主 App `tileTilt(day)` 的轻微物理倾角（-4.5° ~ +5°）。
    static func tileTilt(day: Int) -> Double {
        let tilts: [Double] = [-4.5, 4.0, -3.5, 5.0, -4.0, 3.5]
        return tilts[abs(day) % tilts.count]
    }
}

extension Color {
    init(hex: UInt32, opacity: Double = 1.0) {
        let r = Double((hex >> 16) & 0xff) / 255.0
        let g = Double((hex >> 8) & 0xff) / 255.0
        let b = Double(hex & 0xff) / 255.0
        self.init(red: r, green: g, blue: b, opacity: opacity)
    }
}
