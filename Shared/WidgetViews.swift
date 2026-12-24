import SwiftUI
import WidgetKit

// MARK: - Timeline

struct DaysEntry: TimelineEntry {
    let date: Date
    let day: Date
}

// MARK: - Theme

private enum WidgetPalette {
    static let ink = Color(red: 0.08, green: 0.09, blue: 0.11)
    static let inkMuted = Color(red: 0.56, green: 0.58, blue: 0.62)
    static let inkFaint = Color(red: 0.80, green: 0.82, blue: 0.85)
    static let holidayOff = Color(red: 0.15, green: 0.70, blue: 0.45)
    static let holidayWork = Color(red: 0.95, green: 0.54, blue: 0.16)
    static let solarTerm = Color(red: 0.24, green: 0.46, blue: 0.98)
}

private enum WidgetFormat {
    static let weekday: DateFormatter = {
        let f = DateFormatter()
        f.locale = Locale(identifier: "zh_CN")
        f.dateFormat = "EEE"
        return f
    }()
}

struct WidgetBackground: View {
    var body: some View {
        LinearGradient(
            colors: [
                Color.white,
                Color(red: 0.975, green: 0.978, blue: 0.985)
            ],
            startPoint: .top,
            endPoint: .bottom
        )
    }
}

/// 桌面小组件顶部的迷你活页装订环装饰条。
private struct MiniBindingRings: View {
    let count: Int

    var body: some View {
        HStack(spacing: 0) {
            ForEach(0..<count, id: \.self) { index in
                ZStack(alignment: .top) {
                    Circle()
                        .fill(Color.black.opacity(0.24))
                        .frame(width: 5.5, height: 5.5)
                        .offset(y: 4)
                    Capsule(style: .continuous)
                        .fill(LinearGradient(
                            colors: [Color(white: 0.58), Color(white: 0.94), Color(white: 0.56)],
                            startPoint: .leading,
                            endPoint: .trailing
                        ))
                        .frame(width: 3, height: 7.5)
                }
                .frame(width: 6, height: 10, alignment: .top)
                if index < count - 1 {
                    Spacer(minLength: 0)
                }
            }
        }
        .padding(.horizontal, 6)
    }
}

// MARK: - Entry view

struct DaysWidgetEntryView: View {
    let family: WidgetFamily
    let entry: DaysEntry

    var body: some View {
        Group {
            switch family {
            case .systemSmall:
                SmallMonthWidget(day: entry.day)
            case .systemMedium:
                MediumMonthWidget(day: entry.day)
            case .accessoryRectangular:
                RectangularWidget(day: entry.day)
            case .accessoryInline:
                InlineWidget(day: entry.day)
            case .accessoryCircular:
                CircularWidget(day: entry.day)
            default:
                SmallMonthWidget(day: entry.day)
            }
        }
        .containerBackground(for: .widget) {
            if family == .systemSmall || family == .systemMedium {
                WidgetBackground()
            } else {
                Color.clear
            }
        }
    }
}

// MARK: - Home screen

struct MiniMonthGrid: View {
    let month: Date
    let today: Date
    let cellHeight: CGFloat
    let fontSize: CGFloat

    private let cal = DayCalc.calendar

    var body: some View {
        let cells = DayCalc.gridDays(for: month)
        let rowCount = max(1, cells.count / 7)
        let currentMonthDays = cells.filter { cal.isDate($0, equalTo: month, toGranularity: .month) }
        let infos = Dictionary(uniqueKeysWithValues: currentMonthDays.map { d -> (Date, DayCalendarInfo) in
            let start = DayCalc.startOfDay(d)
            return (start, ChineseCalendar.info(on: start))
        })

        VStack(spacing: 2.5) {
            HStack(spacing: 0) {
                ForEach(["一", "二", "三", "四", "五", "六", "日"], id: \.self) { w in
                    Text(w)
                        .font(.system(size: 7.5, weight: .medium))
                        .foregroundStyle(WidgetPalette.inkMuted)
                        .frame(maxWidth: .infinity)
                }
            }
            VStack(spacing: 1.5) {
                ForEach(0..<rowCount, id: \.self) { row in
                    HStack(spacing: 0) {
                        ForEach(0..<7, id: \.self) { col in
                            let index = row * 7 + col
                            if index < cells.count {
                                let day = cells[index]
                                let start = DayCalc.startOfDay(day)
                                let inMonth = cal.isDate(start, equalTo: month, toGranularity: .month)
                                let info = inMonth ? (infos[start] ?? DayCalendarInfo()) : DayCalendarInfo()
                                let isToday = inMonth && cal.isDate(start, inSameDayAs: today)

                                Text(verbatim: "\(cal.component(.day, from: day))")
                                    .font(.system(size: fontSize, weight: isToday ? .bold : .medium, design: .rounded))
                                    .foregroundStyle(isToday ? Color.white : (inMonth ? WidgetPalette.ink : WidgetPalette.inkFaint))
                                    .frame(maxWidth: .infinity)
                                    .frame(height: cellHeight)
                                    .background {
                                        if isToday {
                                            Circle()
                                                .fill(WidgetPalette.ink)
                                                .frame(width: cellHeight + 1, height: cellHeight + 1)
                                        }
                                    }
                                    .overlay(alignment: .bottom) {
                                        if !isToday, info.holiday != nil || info.solarTerm != nil {
                                            Circle()
                                                .fill(dotColor(for: info))
                                                .frame(width: 2.5, height: 2.5)
                                                .offset(y: 1)
                                        }
                                    }
                            }
                        }
                    }
                }
            }
        }
    }

    private func dotColor(for info: DayCalendarInfo) -> Color {
        if let holiday = info.holiday {
            return holiday.isWork ? WidgetPalette.holidayWork : WidgetPalette.holidayOff
        }
        return WidgetPalette.solarTerm
    }
}

struct SmallMonthWidget: View {
    let day: Date

    var body: some View {
        let month = DayCalc.startOfMonth(day)
        VStack(alignment: .leading, spacing: 4) {
            MiniBindingRings(count: 7)
                .padding(.top, -4)

            HStack(alignment: .firstTextBaseline, spacing: 4) {
                Text(DayFormatters.monthTitle.string(from: month))
                    .font(.system(size: 13.5, weight: .bold, design: .rounded))
                    .foregroundStyle(WidgetPalette.ink)
                Text(verbatim: "\(DayCalc.calendar.component(.year, from: month))")
                    .font(.system(size: 11, weight: .medium, design: .rounded))
                    .foregroundStyle(WidgetPalette.inkMuted)
                Spacer(minLength: 0)
            }
            MiniMonthGrid(month: month, today: day, cellHeight: 12.5, fontSize: 8)
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .topLeading)
    }
}

struct MediumMonthWidget: View {
    let day: Date

    var body: some View {
        let month = DayCalc.startOfMonth(day)
        let info = ChineseCalendar.info(on: day)
        let cal = DayCalc.calendar
        VStack(alignment: .leading, spacing: 6) {
            MiniBindingRings(count: 13)
                .padding(.top, -4)

            HStack(alignment: .top, spacing: 14) {
                VStack(alignment: .leading, spacing: 3) {
                    HStack(alignment: .firstTextBaseline, spacing: 4) {
                        Text(DayFormatters.monthTitle.string(from: month))
                            .font(.system(size: 14, weight: .bold, design: .rounded))
                            .foregroundStyle(WidgetPalette.ink)
                        Text(verbatim: "\(cal.component(.year, from: month))")
                            .font(.system(size: 12, weight: .medium, design: .rounded))
                            .foregroundStyle(WidgetPalette.inkMuted)
                        Spacer(minLength: 0)
                    }
                    MiniMonthGrid(month: month, today: day, cellHeight: 12.5, fontSize: 8)
                }
                .frame(width: 164)

                Rectangle()
                    .fill(Color.black.opacity(0.06))
                    .frame(width: 1)
                    .padding(.vertical, 4)

                VStack(alignment: .leading, spacing: 3) {
                    Text(WidgetFormat.weekday.string(from: day))
                        .font(.system(size: 11, weight: .semibold))
                        .foregroundStyle(WidgetPalette.inkMuted)
                    Text(verbatim: "\(cal.component(.day, from: day))")
                        .font(.system(size: 38, weight: .bold, design: .rounded))
                        .foregroundStyle(WidgetPalette.ink)
                        .padding(.vertical, -4)
                    if let lunar = info.lunarFull {
                        Text(lunar)
                            .font(.system(size: 10.5, weight: .medium))
                            .foregroundStyle(WidgetPalette.inkMuted)
                            .lineLimit(1)
                            .minimumScaleFactor(0.75)
                    }
                    HStack(spacing: 4) {
                        if let holiday = info.holiday {
                            Text(holiday.name)
                                .font(.system(size: 9.5, weight: .semibold))
                                .foregroundStyle(.white)
                                .padding(.horizontal, 6)
                                .padding(.vertical, 2)
                                .background(Capsule().fill(holiday.isWork ? WidgetPalette.holidayWork : WidgetPalette.holidayOff))
                        }
                        if let term = info.solarTerm {
                            Text(term)
                                .font(.system(size: 10, weight: .semibold))
                                .foregroundStyle(WidgetPalette.solarTerm)
                        }
                    }
                    .padding(.top, 2)
                }
                .frame(maxWidth: .infinity, alignment: .leading)
            }
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .topLeading)
    }
}

// MARK: - Lock screen

struct RectangularWidget: View {
    let day: Date

    var body: some View {
        let info = ChineseCalendar.info(on: day)
        VStack(alignment: .leading, spacing: 1) {
            Text(DayFormatters.dayTitle.string(from: day))
                .font(.headline)
                .lineLimit(1)
            if let detail = info.detailText {
                Text(detail)
                    .font(.caption)
                    .lineLimit(2)
                    .widgetAccentable()
            }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
    }
}

struct InlineWidget: View {
    let day: Date

    var body: some View {
        Text(inlineText)
    }

    private var inlineText: String {
        let info = ChineseCalendar.info(on: day)
        let base = DayFormatters.dayTitle.string(from: day)
        if let name = info.holiday?.name { return "\(base) · \(name)" }
        if let term = info.solarTerm { return "\(base) · \(term)" }
        if let lunar = info.lunarShort { return "\(base) · \(lunar)" }
        return base
    }
}

struct CircularWidget: View {
    let day: Date

    var body: some View {
        let info = ChineseCalendar.info(on: day)
        let cal = DayCalc.calendar
        let sub: String = {
            if let name = info.holiday?.name { return String(name.prefix(3)) }
            if let term = info.solarTerm { return String(term.prefix(3)) }
            return WidgetFormat.weekday.string(from: day)
        }()
        ZStack {
            AccessoryWidgetBackground()
            VStack(spacing: 0) {
                Text(verbatim: "\(cal.component(.day, from: day))")
                    .font(.system(size: 19, weight: .bold, design: .rounded))
                Text(sub)
                    .font(.system(size: 8, weight: .semibold))
                    .minimumScaleFactor(0.6)
                    .lineLimit(1)
            }
        }
    }
}
