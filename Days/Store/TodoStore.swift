import Foundation
import Observation

struct DaySummary: Equatable {
    let primaryCategory: TodoCategory
    let totalCount: Int
    let doneCount: Int

    var isAllDone: Bool { totalCount > 0 && doneCount == totalCount }
}

@Observable
final class TodoStore {
    private(set) var items: [TodoItem] = []

    private let calendar: Calendar
    private let fileURL: URL?

    init() {
        var cal = Calendar.current
        cal.firstWeekday = 2
        calendar = cal
        fileURL = Self.makeFileURL()
        load()
        syncWidgetSnapshot()
        NotificationManager.shared.syncAll(items)
    }

    // MARK: - Queries

    func items(on day: Date) -> [TodoItem] {
        items
            .filter { calendar.isDate($0.date, inSameDayAs: day) }
            .sorted(by: TodoItem.displaySort)
    }

    func items(inMonthOf date: Date) -> [TodoItem] {
        items.filter { calendar.isDate($0.date, equalTo: date, toGranularity: .month) }
    }

    /// 每个有事项的日期的汇总信息（主分类优先取未完成事项，用于日历格子图标与完成角标）。
    func daySummaries(inMonthOf date: Date) -> [Date: DaySummary] {
        let grouped = Dictionary(grouping: items(inMonthOf: date)) { calendar.startOfDay(for: $0.date) }
        var result: [Date: DaySummary] = [:]
        result.reserveCapacity(grouped.count)
        for (day, dayItems) in grouped {
            let sorted = dayItems.sorted(by: TodoItem.displaySort)
            guard let first = sorted.first else { continue }
            let doneCount = sorted.filter(\.isDone).count
            result[day] = DaySummary(
                primaryCategory: first.category,
                totalCount: sorted.count,
                doneCount: doneCount
            )
        }
        return result
    }

    var pendingCount: Int { items.filter { !$0.isDone && $0.subscriptionIcon == nil }.count }

    var doneCount: Int { items.filter(\.isDone).count }

    // MARK: - Mutations

    func add(_ item: TodoItem) {
        items.append(item)
        save()
        NotificationManager.shared.sync(item)
    }

    func update(_ item: TodoItem) {
        guard let index = items.firstIndex(where: { $0.id == item.id }) else { return }
        items[index] = item
        save()
        NotificationManager.shared.sync(item)
    }

    func toggleDone(_ item: TodoItem) {
        guard item.subscriptionIcon == nil, let index = items.firstIndex(where: { $0.id == item.id }) else { return }
        items[index].isDone.toggle()
        save()
        NotificationManager.shared.sync(items[index])
    }

    func delete(_ item: TodoItem) {
        items.removeAll { $0.id == item.id }
        save()
        NotificationManager.shared.cancel(id: item.id)
    }

    // MARK: - Persistence

    private static func makeFileURL() -> URL? {
        guard let dir = try? FileManager.default.url(
            for: .applicationSupportDirectory,
            in: .userDomainMask,
            appropriateFor: nil,
            create: true
        ) else { return nil }
        let folder = dir.appendingPathComponent("Days", isDirectory: true)
        try? FileManager.default.createDirectory(at: folder, withIntermediateDirectories: true)
        return folder.appendingPathComponent("items.json")
    }

    private func load() {
        guard let fileURL, let data = try? Data(contentsOf: fileURL) else { return }
        let decoder = JSONDecoder()
        decoder.dateDecodingStrategy = .iso8601
        if let decoded = try? decoder.decode([TodoItem].self, from: data) {
            items = decoded
        }
    }

    private func save() {
        guard let fileURL else { return }
        let encoder = JSONEncoder()
        encoder.dateEncodingStrategy = .iso8601
        encoder.outputFormatting = [.prettyPrinted, .sortedKeys]
        if let data = try? encoder.encode(items) {
            try? data.write(to: fileURL, options: .atomic)
        }
        syncWidgetSnapshot()
    }

    func syncWidgetSnapshot(showLunar: Bool? = nil, showFestival: Bool? = nil) {
        let lunarEnabled = showLunar
            ?? (UserDefaults.standard.object(forKey: "days.showLunarOnGrid") as? Bool ?? true)
        let festivalEnabled = showFestival
            ?? (UserDefaults.standard.object(forKey: "days.showFestivalOnGrid") as? Bool ?? true)
        let now = Date()
        let todayStart = DayCalc.startOfDay(now)

        // 同步全部已有待办日期摘要，桌面小组件翻到任意月份都能直接渲染待办方牌
        let hideCompleted = UserDefaults.standard.bool(forKey: "days.hideCompleted")
        let grouped = Dictionary(grouping: items.lazy.filter { !hideCompleted || !$0.isDone }) { calendar.startOfDay(for: $0.date) }
        var summaries: [String: WidgetDaySummary] = [:]
        summaries.reserveCapacity(grouped.count)
        for (day, dayItems) in grouped {
            let sorted = dayItems.sorted(by: TodoItem.displaySort)
            guard let first = sorted.first else { continue }
            let doneCount = sorted.filter(\.isDone).count
            let subscription = sorted.first { $0.subscriptionIcon != nil }
            summaries[WidgetSync.dayKey(for: day)] = WidgetDaySummary(
                category: subscription?.subscriptionIcon ?? first.category.rawValue,
                total: sorted.count,
                done: doneCount
            )
        }

        let todayPreviews = (grouped[todayStart] ?? []).sorted(by: TodoItem.displaySort).prefix(3).map { item in
            WidgetTodoPreview(
                id: item.id.uuidString,
                title: item.subscriptionIcon == nil ? item.title : "\(item.title) 到期",
                category: item.subscriptionIcon ?? item.category.rawValue,
                timeText: item.timeText,
                done: item.isDone
            )
        }

        WidgetSync.save(WidgetSnapshot(
            showLunar: lunarEnabled,
            showFestival: festivalEnabled,
            display: .current,
            daySummaries: summaries,
            todayItems: todayPreviews
        ))
    }
}
