import Foundation
import Observation
import UserNotifications

@Observable
final class NotificationManager {
    static let shared = NotificationManager()

    private let center = UNUserNotificationCenter.current()

    private init() {}

    private(set) var authorization: UNAuthorizationStatus?

    var status: String {
        guard let authorization else { return "读取中" }
        switch authorization {
        case .authorized: return "已允许"
        case .provisional: return "静默推送"
        case .ephemeral: return "临时允许"
        case .denied: return "已关闭"
        case .notDetermined: return "尚未询问"
        @unknown default: return "未知"
        }
    }

    @MainActor
    func refreshStatus() async {
        authorization = await center.notificationSettings().authorizationStatus
    }

    func requestAuthorization() async -> Bool {
        do {
            return try await center.requestAuthorization(options: [.alert, .sound, .badge])
        } catch {
            return false
        }
    }

    /// 为单条待办同步本地通知：完成、删除或关闭提醒时取消。
    func sync(_ item: TodoItem) {
        cancel(id: item.id)
        if let fireDate = item.reminderDate(after: Date()) {
            schedule(item, at: fireDate)
        }
    }

    func cancel(id: UUID) {
        center.removePendingNotificationRequests(withIdentifiers: [id.uuidString])
    }

    func syncAll(_ items: [TodoItem]) {
        center.getPendingNotificationRequests { [weak self] pending in
            guard let self else { return }
            let now = Date()
            let valid = Set(items.filter { $0.reminderDate(after: now) != nil }.map { $0.id.uuidString })
            let stale = pending.map(\.identifier).filter { !valid.contains($0) }
            if !stale.isEmpty {
                self.center.removePendingNotificationRequests(withIdentifiers: stale)
            }
            for item in items {
                if let fireDate = item.reminderDate(after: now) {
                    self.schedule(item, at: fireDate)
                }
            }
        }
    }

    private func schedule(_ item: TodoItem, at fireDate: Date) {
        let content = UNMutableNotificationContent()
        if item.subscriptionIcon != nil {
            content.title = "\(item.title) · 订阅到期"
            let expiry = item.date.formatted(.dateTime.month().day().hour().minute())
            content.body = item.note.isEmpty ? expiry : "\(expiry) · \(item.note)"
        } else {
            content.title = item.title
            content.body = item.note.isEmpty ? "\(item.category.emoji) \(item.category.title)" : item.note
        }
        content.sound = .default

        let components = Calendar.current.dateComponents([.year, .month, .day, .hour, .minute], from: fireDate)
        let trigger = UNCalendarNotificationTrigger(dateMatching: components, repeats: false)
        let request = UNNotificationRequest(identifier: item.id.uuidString, content: content, trigger: trigger)
        center.add(request, withCompletionHandler: nil)
    }
}
