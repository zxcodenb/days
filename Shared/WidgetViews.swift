import SwiftUI
import WidgetKit

// MARK: - Timeline

struct DaysEntry: TimelineEntry {
    let date: Date
    let day: Date
}

// MARK: - Theme


private let widgetAccent = Color(red: 0.27, green: 0.48, blue: 0.93)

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
                Color(red: 0.40, green: 0.41, blue: 0.44),
                Color(red: 0.18, green: 0.19, blue: 0.21)
            ],
            startPoint: .topLeading,
            endPoint: .bottomTrailing
        )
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
        let days = DayCalc.daysInMonth(month)
        let leading = DayCalc.leadingEmptyDays(month)
        let trailing = max(0, 42 - leading - days.count)
        let cells: [Date?] = Array(repeating: nil, count: leading) + days.map { Optional($0) } + Array(repeating: nil, count: trailing)
        let infos = Dictionary(uniqueKeysWithValues: days.map { d -> (Date, DayCalendarInfo) in
            let start = DayCalc.startOfDay(d)
            return (start, ChineseCalendar.info(on: start))
        })

        VStack(spacing: 3) {
            HStack(spacing: 0) {
                ForEach(["一", "二", "三", "四", "五", "六", "日"], id: \.self) { w in
                    Text(w)
                        .font(.system(size: 8, weight: .semibold))
                        .foregroundStyle(.white.opacity(0.55))
                        .frame(maxWidth: .infinity)
                }
            }
            VStack(spacing: 2) {
                ForEach(0..<6, id: \.self) { row in
                    HStack(spacing: 0) {
                        ForEach(0..<7, id: \.self) { col in
                            let index = row * 7 + col
                            if index < cells.count, let day = cells[index] {
                                let start = DayCalc.startOfDay(day)
                                let info = infos[start] ?? DayCalendarInfo()
                                let isToday = cal.isDate(start, inSameDayAs: today)
                                Text(verbatim: "\(cal.component(.day, from: day))")
                                    .font(.system(size: fontSize, weight: isToday ? .bold : .medium, design: .rounded))
                                    .foregroundStyle(isToday ? .white : Color.white.opacity(0.92))
                                    .frame(maxWidth: .infinity)
                                    .frame(height: cellHeight)
                                    .background {
                                        if isToday {
                                            RoundedRectangle(cornerRadius: 4.5, style: .continuous)
                                                .fill(widgetAccent)
                                        }
                                    }
                                    .overlay(alignment: .bottom) {
                                        if info.holiday != nil || info.solarTerm != nil {
                                            Circle()
                                                .fill(info.holiday != nil ? Color.orange : Color.cyan)
                                                .frame(width: 2.5, height: 2.5)
                                                .offset(y: 1)
                                        }
                                    }
                            } else {
                                Color.clear
                                    .frame(height: cellHeight)
                            }
                        }
                    }
                }
            }
        }
    }
}

struct SmallMonthWidget: View {
    let day: Date

    var body: some View {
        let month = DayCalc.startOfMonth(day)
        VStack(alignment: .leading, spacing: 4) {
            HStack(alignment: .firstTextBaseline) {
                Text(DayFormatters.monthTitle.string(from: month))
                    .font(.system(size: 15, weight: .bold, design: .rounded))
                    .foregroundStyle(.white)
                Spacer(minLength: 0)
                Text(verbatim: "\(DayCalc.calendar.component(.year, from: month))")
                    .font(.system(size: 10, weight: .medium))
                    .foregroundStyle(.white.opacity(0.55))
            }
            MiniMonthGrid(month: month, today: day, cellHeight: 13, fontSize: 8)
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
        HStack(alignment: .top, spacing: 12) {
            VStack(alignment: .leading, spacing: 4) {
                HStack(alignment: .firstTextBaseline) {
                    Text(DayFormatters.monthTitle.string(from: month))
                        .font(.system(size: 15, weight: .bold, design: .rounded))
                        .foregroundStyle(.white)
                    Spacer(minLength: 0)
                    Text(verbatim: "\(cal.component(.year, from: month))")
                        .font(.system(size: 10, weight: .medium))
                        .foregroundStyle(.white.opacity(0.55))
                }
                MiniMonthGrid(month: month, today: day, cellHeight: 13, fontSize: 8)
            }
            .frame(width: 160)

            VStack(alignment: .leading, spacing: 2) {
                Text(verbatim: "\(cal.component(.day, from: day))")
                    .font(.system(size: 34, weight: .bold, design: .rounded))
                    .foregroundStyle(.white)
                Text(WidgetFormat.weekday.string(from: day))
                    .font(.system(size: 11, weight: .semibold))
                    .foregroundStyle(.white.opacity(0.8))
                if let lunar = info.lunarFull {
                    Text(lunar)
                        .font(.system(size: 10))
                        .foregroundStyle(.white.opacity(0.75))
                        .lineLimit(1)
                        .minimumScaleFactor(0.7)
                }
                HStack(spacing: 4) {
                    if let holiday = info.holiday {
                        Text(holiday.name)
                            .font(.system(size: 10, weight: .semibold))
                            .foregroundStyle(.white)
                            .padding(.horizontal, 5)
                            .padding(.vertical, 1.5)
                            .background(Capsule().fill(holiday.isWork ? Color.orange : Color.green.opacity(0.85)))
                    }
                    if let term = info.solarTerm {
                        Text(term)
                            .font(.system(size: 10, weight: .medium))
                            .foregroundStyle(.cyan)
                    }
                }
            }
            .frame(maxWidth: .infinity, alignment: .leading)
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
