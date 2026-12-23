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
        case .work: return Color(red: 0.30, green: 0.50, blue: 1.00)
        case .life: return Color(red: 1.00, green: 0.58, blue: 0.25)
        case .study: return Color(red: 0.55, green: 0.42, blue: 1.00)
        case .sport: return Color(red: 0.16, green: 0.74, blue: 0.62)
        case .health: return Color(red: 1.00, green: 0.36, blue: 0.52)
        case .other: return Color(red: 0.50, green: 0.52, blue: 0.58)
        }
    }
}

struct TodoItem: Identifiable, Codable, Hashable {
    var id: UUID = UUID()
    var title: String
    var note: String = ""
    var date: Date
    var category: TodoCategory = .life
    var isDone: Bool = false
    var hasReminder: Bool = false
    var createdAt: Date = Date()

    var timeText: String { DayFormatters.time.string(from: date) }

    /// 未完成在前，各自按时间升序。
    static func displaySort(_ lhs: TodoItem, _ rhs: TodoItem) -> Bool {
        if lhs.isDone != rhs.isDone { return !lhs.isDone }
        return lhs.date < rhs.date
    }
}
