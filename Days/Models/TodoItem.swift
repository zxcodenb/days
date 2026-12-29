import Foundation
import SwiftUI

enum TodoCategory: String, Codable, CaseIterable, Identifiable {
    case work, life, study, sport, health, other

    var id: String { rawValue }

    var title: String {
        switch self {
        case .work: return "工作"
        case .life: return "生活"
        case .study: return "学习"
        case .sport: return "运动"
        case .health: return "健康"
        case .other: return "其他"
        }
    }

    var emoji: String {
        switch self {
        case .work: return "💼"
        case .life: return "🏠"
        case .study: return "📚"
        case .sport: return "🏃"
        case .health: return "💊"
        case .other: return "📌"
        }
    }

    var tint: Color {
        switch self {
        case .work: return Color(red: 0.24, green: 0.48, blue: 0.98)
        case .life: return Color(red: 0.98, green: 0.54, blue: 0.22)
        case .study: return Color(red: 0.50, green: 0.38, blue: 0.96)
        case .sport: return Color(red: 0.13, green: 0.72, blue: 0.48)
        case .health: return Color(red: 0.96, green: 0.32, blue: 0.46)
        case .other: return Color(red: 0.22, green: 0.24, blue: 0.28)
        }
    }

    var symbolName: String {
        switch self {
        case .work: return "briefcase.fill"
        case .life: return "house.fill"
        case .study: return "book.closed.fill"
        case .sport: return "figure.run"
        case .health: return "heart.fill"
        case .other: return "star.fill"
        }
    }

    /// 日历格子上立体图标方牌的背景渐变。
    var tileGradient: [Color] {
        switch self {
        case .work: return [Color(red: 0.31, green: 0.56, blue: 1.00), Color(red: 0.16, green: 0.38, blue: 0.92)]
        case .life: return [Color(red: 1.00, green: 0.64, blue: 0.28), Color(red: 0.94, green: 0.44, blue: 0.16)]
        case .study: return [Color(red: 0.60, green: 0.46, blue: 1.00), Color(red: 0.42, green: 0.28, blue: 0.88)]
        case .sport: return [Color(red: 0.20, green: 0.82, blue: 0.54), Color(red: 0.09, green: 0.62, blue: 0.38)]
        case .health: return [Color(red: 1.00, green: 0.42, blue: 0.54), Color(red: 0.88, green: 0.22, blue: 0.38)]
        case .other: return [Color(red: 0.24, green: 0.26, blue: 0.30), Color(red: 0.12, green: 0.13, blue: 0.16)]
        }
    }
}

struct TodoItem: Identifiable, Codable, Hashable {
    struct SubscriptionTerm: Codable, Hashable {
        let start: Date
        let months: Int
    }

    var id: UUID = UUID()
    var title: String
    var note: String = ""
    var date: Date
    var category: TodoCategory = .life
    var isDone: Bool = false
    var hasReminder: Bool = false
    var createdAt: Date = Date()
    // 旧版待办没有提前量，仍在待办时间提醒。
    var reminderLead: Int?
    // 订阅沿用 date 存储到期时间。普通待办（包括已有数据）没有服务标识。
    var subscriptionIcon: String?
    var subscriptionTerm: SubscriptionTerm?

    func reminderDate(after now: Date) -> Date? {
        guard hasReminder, !isDone else { return nil }
        let fireDate = date.addingTimeInterval(-Double(reminderLead ?? 0) * 60)
        return fireDate > now ? fireDate : nil
    }

    var timeText: String { DayFormatters.time.string(from: date) }

    /// 未完成在前，各自按时间升序。
    static func displaySort(_ lhs: TodoItem, _ rhs: TodoItem) -> Bool {
        if lhs.isDone != rhs.isDone { return !lhs.isDone }
        return lhs.date < rhs.date
    }
}
