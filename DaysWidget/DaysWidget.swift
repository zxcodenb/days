import SwiftUI
import WidgetKit

struct DaysProvider: TimelineProvider {
    func placeholder(in context: Context) -> DaysEntry {
        let today = DayCalc.startOfDay(Date())
        return DaysEntry(
            date: Date(),
            day: today,
            displayedMonth: DayCalc.startOfMonth(today),
            snapshot: Self.sampleSnapshot()
        )
    }

    func getSnapshot(in context: Context, completion: @escaping (DaysEntry) -> Void) {
        let today = DayCalc.startOfDay(Date())
        let loaded = WidgetSync.load()
        let snapshot = context.isPreview && loaded.daySummaries.isEmpty ? Self.sampleSnapshot() : loaded
        let displayed = context.isPreview ? DayCalc.startOfMonth(today) : Self.displayedMonth(for: today)
        completion(DaysEntry(date: Date(), day: today, displayedMonth: displayed, snapshot: snapshot))
    }

    func getTimeline(in context: Context, completion: @escaping (Timeline<DaysEntry>) -> Void) {
        let cal = DayCalc.calendar
        let now = Date()
        let today = DayCalc.startOfDay(now)
        let tomorrow = cal.date(byAdding: .day, value: 1, to: today) ?? today.addingTimeInterval(86_400)
        let snapshot = WidgetSync.load()
        let todayMonth = Self.displayedMonth(for: today)
        let tomorrowMonth = cal.isDate(today, equalTo: tomorrow, toGranularity: .month)
            ? todayMonth
            : DayCalc.startOfMonth(tomorrow)
        let entries = [
            DaysEntry(date: now, day: today, displayedMonth: todayMonth, snapshot: snapshot),
            DaysEntry(date: tomorrow, day: tomorrow, displayedMonth: tomorrowMonth, snapshot: snapshot)
        ]
        let refresh = cal.date(byAdding: .day, value: 2, to: today) ?? tomorrow
        completion(Timeline(entries: entries, policy: .after(refresh)))
    }

    private static func displayedMonth(for today: Date) -> Date {
        let base = DayCalc.startOfMonth(today)
        let offset = WidgetSync.loadMonthOffset(referenceDate: today)
        guard offset != 0 else { return base }
        return DayCalc.calendar.date(byAdding: .month, value: offset, to: base) ?? base
    }

    private static func sampleSnapshot() -> WidgetSnapshot {
        let cal = DayCalc.calendar
        let now = Date()
        let monthStart = DayCalc.startOfMonth(now)
        func key(_ day: Int) -> String {
            let d = cal.date(byAdding: .day, value: day - 1, to: monthStart) ?? now
            return WidgetSync.dayKey(for: d)
        }
        return WidgetSnapshot(
            showLunar: true,
            showFestival: true,
            daySummaries: [
                key(2): WidgetDaySummary(category: "work", total: 1, done: 1),
                key(6): WidgetDaySummary(category: "sport", total: 1, done: 1),
                key(12): WidgetDaySummary(category: "life", total: 1, done: 0),
                key(18): WidgetDaySummary(category: "health", total: 1, done: 0),
                key(24): WidgetDaySummary(category: "work", total: 2, done: 0),
                key(26): WidgetDaySummary(category: "study", total: 1, done: 0)
            ],
            todayItems: [
                WidgetTodoPreview(id: "preview-1", title: "晨会同步进度", category: "work", timeText: "09:30", done: false)
            ]
        )
    }
}

// MARK: - Widget

@main
struct DaysWidgetBundle: WidgetBundle {
    var body: some Widget {
        DaysCalendarWidget()
    }
}

struct DaysWidgetContainer: View {
    @Environment(\.widgetFamily) private var family
    let entry: DaysEntry

    var body: some View {
        DaysWidgetEntryView(family: family, entry: entry)
    }
}

struct DaysCalendarWidget: Widget {
    var body: some WidgetConfiguration {
        StaticConfiguration(kind: "DaysCalendarWidget", provider: DaysProvider()) { entry in
            DaysWidgetContainer(entry: entry)
        }
        .configurationDisplayName("Days 台历")
        .description("拟物化螺旋装订台历，含法定节假日、调休补班与待办方牌")
        .contentMarginsDisabled()
        .supportedFamilies([
            .systemSmall,
            .systemMedium,
            .systemLarge,
            .accessoryCircular,
            .accessoryRectangular,
            .accessoryInline
        ])
    }
}

