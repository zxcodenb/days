import Foundation
import UserNotifications

final class NotificationManager {
    static let shared = NotificationManager()

    private let center = UNUserNotificationCenter.current()

    private init() {}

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
        guard item.hasReminder, !item.isDone, item.date > Date() else { return }
        schedule(item)
    }

    func cancel(id: UUID) {
        center.removePendingNotificationRequests(withIdentifiers: [id.uuidString])
    }

    func syncAll(_ items: [TodoItem]) {
        center.getPendingNotificationRequests { [weak self] pending in
            guard let self else { return }
            let valid = Set(items.filter { $0.hasReminder && !$0.isDone && $0.date > Date() }.map { $0.id.uuidString })
            let stale = pending.map(\.identifier).filter { !valid.contains($0) }
            if !stale.isEmpty {
                self.center.removePendingNotificationRequests(withIdentifiers: stale)
            }
            for item in items where item.hasReminder && !item.isDone && item.date > Date() {
                self.schedule(item)
            }
        }
    }

    private func schedule(_ item: TodoItem) {
        let content = UNMutableNotificationContent()
        content.title = item.title
        content.body = item.note.isEmpty ? "\(item.category.emoji) \(item.category.title)" : item.note
        content.sound = .default

        let components = Calendar.current.dateComponents([.year, .month, .day, .hour, .minute], from: item.date)
        let trigger = UNCalendarNotificationTrigger(dateMatching: components, repeats: false)
        let request = UNNotificationRequest(identifier: item.id.uuidString, content: content, trigger: trigger)
        center.add(request, withCompletionHandler: nil)
    }
}
