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

    var pendingCount: Int { items.filter { !$0.isDone }.count }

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
        guard let index = items.firstIndex(where: { $0.id == item.id }) else { return }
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
    }

        let now = Date()
        }

    }
}
