import SwiftUI
import WidgetKit

struct DaysProvider: TimelineProvider {
    func placeholder(in context: Context) -> DaysEntry {
        DaysEntry(date: Date(), day: DayCalc.startOfDay(Date()))
    }

    func getSnapshot(in context: Context, completion: @escaping (DaysEntry) -> Void) {
        completion(DaysEntry(date: Date(), day: DayCalc.startOfDay(Date())))
    }

    func getTimeline(in context: Context, completion: @escaping (Timeline<DaysEntry>) -> Void) {
        let cal = DayCalc.calendar
        let now = Date()
        let today = DayCalc.startOfDay(now)
        let tomorrow = cal.date(byAdding: .day, value: 1, to: today) ?? today.addingTimeInterval(86_400)
        let entries = [
            DaysEntry(date: now, day: today),
            DaysEntry(date: tomorrow, day: tomorrow)
        ]
        let refresh = cal.date(byAdding: .day, value: 2, to: today) ?? tomorrow
        completion(Timeline(entries: entries, policy: .after(refresh)))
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
        .configurationDisplayName("Days 日历")
        .description("当月日历与今日农历、节气、节假日")
        .supportedFamilies([
            .systemSmall,
            .systemMedium,
            .accessoryCircular,
            .accessoryRectangular,
            .accessoryInline
        ])
    }
}

