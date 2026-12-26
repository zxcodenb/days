import AppIntents
import SwiftUI
import WidgetKit

// MARK: - Timeline

struct DaysEntry: TimelineEntry {
    let date: Date
    let day: Date
    var displayedMonth: Date
    var snapshot: WidgetSnapshot = WidgetSnapshot()

    init(date: Date, day: Date, displayedMonth: Date? = nil, snapshot: WidgetSnapshot = WidgetSnapshot()) {
        self.date = date
        self.day = day
        self.displayedMonth = displayedMonth ?? DayCalc.startOfMonth(day)
        self.snapshot = snapshot
    }
}

// MARK: - Theme (1:1 与主 App DaysNSGo 保持一致)

private enum WidgetPalette {
    static let ink = Color(hex: 0x111216)
    static let muted = Color(hex: 0x7b7e86)
    static let mutedLight = Color(hex: 0x9ea1aa)
    static func weekendInk(_ style: CalendarDisplay.Weekend) -> Color {
        switch style {
        case .muted: return Color(hex: 0x555b66)
        case .normal: return ink
        case .blue: return accent
        }
    }
    static let faintInk = Color(hex: 0xc8cad0)
    static let paper = Color.white
    static let accent = Color(hex: 0x356bf2)
    static let holidayOff = Color(hex: 0x20b46c)
    static let holidayWork = Color(hex: 0xd93848)
    static let holidayOffSolidBg = Color(hex: 0xe9f8f0)
    static let holidayWorkSolidBg = Color(hex: 0xfdecee)
}

private enum WidgetFormat {
    static let weekday: DateFormatter = {
        let f = DateFormatter()
        f.locale = Locale(identifier: "zh_CN")
        f.dateFormat = "EEE"
        return f
    }()
}

// MARK: - 拟物化实体台历外壳（金属螺旋装订环 + 2 层堆叠厚纸边 + 纯白主纸页）

struct WidgetDeskCanvasBackground: View {
    var body: some View {
        LinearGradient(
            colors: [
                Color(hex: 0xeeeff3),
                Color(hex: 0xf5f6f9)
            ],
            startPoint: .top,
            endPoint: .bottom
        )
    }
}

/// 横跨台历顶边的立体金属螺旋装订环与纸孔暗影，1:1 复刻主 App `spiralBindingRings()`。
private struct SpiralBindingRings: View {
    let count: Int
    let compact: Bool

    var body: some View {
        let holeSize: CGFloat = compact ? 5.6 : 7.6
        let ringWidth: CGFloat = compact ? 3.4 : 4.4
        let ringHeight: CGFloat = compact ? 13.0 : 18.0
        let totalHeight: CGFloat = compact ? 16.5 : 22.0
        let sideInset: CGFloat = compact ? 14 : 20

        HStack(spacing: 0) {
            ForEach(0..<count, id: \.self) { index in
                ZStack(alignment: .top) {
                    // 纸面上的圆形打孔洞
                    Circle()
                        .fill(
                            LinearGradient(
                                colors: [Color(hex: 0x9ca0aa), Color(hex: 0xdce0e6)],
                                startPoint: .top,
                                endPoint: .bottom
                            )
                        )
                        .frame(width: holeSize, height: holeSize)
                        .offset(y: totalHeight - holeSize)

                    // 穿过纸孔向上拱起的银灰色金属螺旋柱
                    Capsule(style: .continuous)
                        .fill(
                            LinearGradient(
                                stops: [
                                    .init(color: Color(hex: 0x9fa4ae), location: 0.0),
                                    .init(color: Color(hex: 0xfafbfc), location: 0.36),
                                    .init(color: Color(hex: 0xd2d5dc), location: 0.72),
                                    .init(color: Color(hex: 0x888d97), location: 1.0)
                                ],
                                startPoint: .leading,
                                endPoint: .trailing
                            )
                        )
                        .overlay(
                            Capsule(style: .continuous)
                                .stroke(Color.black.opacity(0.08), lineWidth: 0.4)
                        )
                        .frame(width: ringWidth, height: ringHeight)
                        .shadow(color: Color.black.opacity(0.18), radius: 2.2, x: 0, y: 1.6)
                }
                .frame(width: max(holeSize + 2, 9), height: totalHeight, alignment: .top)
                if index < count - 1 {
                    Spacer(minLength: 0)
                }
            }
        }
        .padding(.horizontal, sideInset)
    }
}

/// 拟物化实体台历纸页容器：底部 2 层堆叠厚纸 + 主白纸页 + 顶部金属螺旋装订环。
private struct DeskCalendarShell<Content: View>: View {
    let ringCount: Int
    let compact: Bool
    @ViewBuilder let content: () -> Content

    var body: some View {
        let corner: CGFloat = compact ? 16 : 21
        let topClearance: CGFloat = compact ? 5.5 : 7.5
        let bottomStack: CGFloat = compact ? 6.0 : 7.5
        let sheetHeight: CGFloat = compact ? 22 : 30

        ZStack(alignment: .top) {
            // 底部第 2 层堆叠纸张（最底层）
            VStack {
                Spacer(minLength: 0)
                RoundedRectangle(cornerRadius: corner - 2, style: .continuous)
                    .fill(Color(hex: 0xf2f3f6))
                    .overlay(
                        RoundedRectangle(cornerRadius: corner - 2, style: .continuous)
                            .stroke(Color.black.opacity(0.06), lineWidth: 0.6)
                    )
                    .frame(height: sheetHeight)
                    .padding(.horizontal, compact ? 9 : 12)
                    .shadow(color: Color(hex: 0x101828, opacity: 0.08), radius: compact ? 6 : 10, x: 0, y: compact ? 3 : 5)
            }

            // 底部第 1 层堆叠纸张（次底层）
            VStack {
                Spacer(minLength: 0)
                RoundedRectangle(cornerRadius: corner - 1, style: .continuous)
                    .fill(Color(hex: 0xfafbfc))
                    .overlay(
                        RoundedRectangle(cornerRadius: corner - 1, style: .continuous)
                            .stroke(Color.black.opacity(0.055), lineWidth: 0.6)
                    )
                    .frame(height: sheetHeight)
                    .padding(.horizontal, compact ? 4.5 : 6)
                    .padding(.bottom, compact ? 3.0 : 3.8)
            }

            // 顶层实体白纸页
            content()
                .frame(maxWidth: .infinity, maxHeight: .infinity)
                .background(
                    RoundedRectangle(cornerRadius: corner, style: .continuous)
                        .fill(
                            LinearGradient(
                                colors: [Color.white, Color(hex: 0xfdfdfe)],
                                startPoint: .top,
                                endPoint: .bottom
                            )
                        )
                        .overlay(
                            RoundedRectangle(cornerRadius: corner, style: .continuous)
                                .stroke(Color.black.opacity(0.06), lineWidth: 0.6)
                        )
                        .shadow(color: Color(hex: 0x0f172a, opacity: 0.075), radius: compact ? 8 : 14, x: 0, y: compact ? 4 : 6)
                        .shadow(color: Color(hex: 0x0f172a, opacity: 0.035), radius: 3, x: 0, y: 1.5)
                )
                .padding(.top, topClearance)
                .padding(.bottom, bottomStack)

            // 顶部金属螺旋装订环
            SpiralBindingRings(count: ringCount, compact: compact)
        }
    }
}

/// 方案 A 右上角「休 / 班」微标（与主 App `holidayBadgeNode` 一致）。
private struct HolidayCornerBadge: View {
    let text: String
    let floating: Bool
    var size: CGFloat = 12.5
    var fontSize: CGFloat = 7.8

    var body: some View {
        let isWork = text == "班"
        let fg = isWork ? WidgetPalette.holidayWork : WidgetPalette.holidayOff
        let bg: Color = {
            if floating {
                return isWork ? WidgetPalette.holidayWorkSolidBg : WidgetPalette.holidayOffSolidBg
            }
            return isWork ? WidgetPalette.holidayWork.opacity(0.14) : WidgetPalette.holidayOff.opacity(0.16)
        }()
        let radius: CGFloat = floating ? 4.2 : 3.8

        Text(text)
            .font(.system(size: fontSize, weight: .bold))
            .foregroundStyle(fg)
            .frame(width: size, height: size)
            .background(
                RoundedRectangle(cornerRadius: radius, style: .continuous)
                    .fill(bg)
            )
            .overlay(
                RoundedRectangle(cornerRadius: radius, style: .continuous)
                    .stroke(floating ? WidgetPalette.paper : Color.clear, lineWidth: floating ? 1.0 : 0)
            )
            .shadow(color: floating ? Color.black.opacity(0.12) : .clear, radius: 2, x: 0, y: 0.8)
    }
}

// MARK: - Entry view

struct DaysWidgetEntryView: View {
    let family: WidgetFamily
    let entry: DaysEntry

    var body: some View {
        Group {
            switch family {
            case .systemLarge:
                LargeDeskCalendarWidget(day: entry.day, displayedMonth: entry.displayedMonth, snapshot: entry.snapshot)
            case .systemMedium:
                MediumDeskCalendarWidget(day: entry.day, displayedMonth: entry.displayedMonth, snapshot: entry.snapshot)
            case .systemSmall:
                SmallDeskCalendarWidget(day: entry.day, snapshot: entry.snapshot)
            case .accessoryRectangular:
                RectangularWidget(day: entry.day)
            case .accessoryInline:
                InlineWidget(day: entry.day)
            case .accessoryCircular:
                CircularWidget(day: entry.day)
            default:
                SmallDeskCalendarWidget(day: entry.day, snapshot: entry.snapshot)
            }
        }
        .containerBackground(for: .widget) {
            if family == .systemSmall || family == .systemMedium || family == .systemLarge {
                WidgetDeskCanvasBackground()
            } else {
                Color.clear
            }
        }
    }
}

// MARK: - 大号桌面小组件（1:1 复刻主 App 拟物化螺旋装订台历 + 立体待办方牌 + 休/班微标）

struct LargeDeskCalendarWidget: View {
    let day: Date
    let displayedMonth: Date
    let snapshot: WidgetSnapshot

    private let cal = DayCalc.calendar

    var body: some View {
        let month = DayCalc.startOfMonth(displayedMonth)
        let isCurrentMonth = cal.isDate(month, equalTo: day, toGranularity: .month)
        let todayInfo = ChineseCalendar.info(on: day)
        let cells = DayCalc.gridDays(for: month, sundayFirst: snapshot.display.sundayFirst)
        let rowCount = max(5, cells.count / 7)
        let isSixRows = rowCount >= 6
        let currentMonthDays = cells.filter { cal.isDate($0, equalTo: month, toGranularity: .month) }
        let infos = Dictionary(uniqueKeysWithValues: currentMonthDays.map { d -> (String, DayCalendarInfo) in
            let start = DayCalc.startOfDay(d)
            return (WidgetSync.dayKey(for: start), ChineseCalendar.info(on: start))
        })

        DeskCalendarShell(ringCount: 11, compact: false) {
            VStack(spacing: isSixRows ? 3 : 4) {
                // 页眉：左「12月 2026」，右精简切月微按钮（非本月时附「今」一键回本月）
                HStack(alignment: .center, spacing: 6) {
                    HStack(alignment: .firstTextBaseline, spacing: 4) {
                        Text(DayFormatters.monthTitle.string(from: month))
                            .font(.system(size: 19, weight: .bold, design: .rounded))
                            .foregroundStyle(WidgetPalette.ink)
                            .contentTransition(.numericText())
                        Text(verbatim: "\(cal.component(.year, from: month))")
                            .font(.system(size: 18, weight: .medium, design: .rounded))
                            .foregroundStyle(WidgetPalette.mutedLight)
                            .contentTransition(.numericText())
                    }
                    if isCurrentMonth, let badge = todayInfo.badge {
                        HolidayCornerBadge(text: badge, floating: false, size: 15, fontSize: 9)
                    }
                    Spacer(minLength: 4)
                    HStack(spacing: 5) {
                        if !isCurrentMonth {
                            Button(intent: ResetWidgetMonthIntent()) {
                                Text("今")
                                    .font(.system(size: 10.5, weight: .semibold))
                                    .foregroundStyle(WidgetPalette.ink)
                                    .frame(width: 24, height: 24)
                                    .background(Circle().fill(Color(hex: 0xf1f2f5)))
                            }
                            .buttonStyle(.plain)
                        }
                        Button(intent: ShiftWidgetMonthIntent(delta: -1)) {
                            Image(systemName: "chevron.left")
                                .font(.system(size: 10, weight: .semibold))
                                .foregroundStyle(WidgetPalette.muted)
                                .frame(width: 24, height: 24)
                                .background(Circle().fill(Color(hex: 0xf3f4f7)))
                        }
                        .buttonStyle(.plain)
                        Button(intent: ShiftWidgetMonthIntent(delta: 1)) {
                            Image(systemName: "chevron.right")
                                .font(.system(size: 10, weight: .semibold))
                                .foregroundStyle(WidgetPalette.muted)
                                .frame(width: 24, height: 24)
                                .background(Circle().fill(Color(hex: 0xf3f4f7)))
                        }
                        .buttonStyle(.plain)
                    }
                }
                .padding(.horizontal, 4)
                .padding(.top, 2)

                // 星期表头
                HStack(spacing: 2) {
                    ForEach(snapshot.display.weekdays, id: \.self) { w in
                        Text(w)
                            .font(.system(size: 11, weight: .medium))
                            .foregroundStyle(WidgetPalette.mutedLight)
                            .frame(maxWidth: .infinity)
                    }
                }
                .padding(.bottom, 1)

                // 7 列等宽日期网格
                VStack(spacing: isSixRows ? 2 : 3) {
                    ForEach(0..<rowCount, id: \.self) { row in
                        HStack(spacing: 2) {
                            ForEach(0..<7, id: \.self) { col in
                                let index = row * 7 + col
                                if index < cells.count {
                                    let cellDate = cells[index]
                                    let start = DayCalc.startOfDay(cellDate)
                                    let inMonth = cal.isDate(start, equalTo: month, toGranularity: .month)
                                    let key = WidgetSync.dayKey(for: start)
                                    let info = inMonth ? (infos[key] ?? DayCalendarInfo()) : DayCalendarInfo()
                                    let isToday = inMonth && cal.isDate(start, inSameDayAs: day)
                                    let summary = inMonth ? snapshot.daySummaries[key] : nil
                                    LargeCalendarDayCell(
                                        date: start,
                                        inMonth: inMonth,
                                        isToday: isToday,
                                        info: info,
                                        summary: summary,
                                        showLunar: snapshot.showLunar,
                                        showFestival: snapshot.showFestival,
                                        display: snapshot.display,
                                        compactRow: isSixRows
                                    )
                                }
                            }
                        }
                        .frame(maxHeight: .infinity)
                    }
                }
                .frame(maxHeight: .infinity)
            }
            .padding(.top, 16)
            .padding(.horizontal, 12)
            .padding(.bottom, 10)
        }
        .padding(.horizontal, 10)
        .padding(.top, 5)
        .padding(.bottom, 7)
    }
}

/// 大号小组件单日格：1:1 复刻主 App `calendarDayCell`（待办倾斜方牌 + 右下角日期胶囊 + 右上角休/班微标）。
private struct LargeCalendarDayCell: View {
    let date: Date
    let inMonth: Bool
    let isToday: Bool
    let info: DayCalendarInfo
    let summary: WidgetDaySummary?
    let showLunar: Bool
    let showFestival: Bool
    let display: CalendarDisplay
    let compactRow: Bool

    private let cal = DayCalc.calendar

    var body: some View {
        let dayNum = cal.component(.day, from: date)
        let badge = inMonth ? info.badge : nil

        if !inMonth && display.hideAdjacent {
            Color.clear.frame(maxWidth: .infinity, maxHeight: .infinity)
        } else if inMonth, let summary {
            let tileSize: CGFloat = compactRow ? 27 : 30
            let iconSize: CGFloat = compactRow ? 12.5 : 14
            let grad = WidgetCategoryStyle.gradient(for: summary.category)
            let shadowBase = WidgetCategoryStyle.shadowColor(for: summary.category)
            let pillBg = isToday ? WidgetPalette.ink : WidgetPalette.paper
            let pillFg = isToday ? WidgetPalette.paper : WidgetPalette.ink

            ZStack {
                // 立体彩色圆角图标方牌（微倾角 + 渐变 + 投影）
                RoundedRectangle(cornerRadius: compactRow ? 8 : 9, style: .continuous)
                    .fill(
                        LinearGradient(
                            colors: grad,
                            startPoint: .topLeading,
                            endPoint: .bottomTrailing
                        )
                    )
                    .frame(width: tileSize, height: tileSize)
                    .overlay(
                        Image(systemName: WidgetCategoryStyle.symbolName(for: summary.category))
                            .font(.system(size: iconSize, weight: .semibold))
                            .foregroundStyle(WidgetPalette.paper)
                    )
                    .opacity(summary.isAllDone ? 0.80 : 1.0)
                    .rotationEffect(.degrees(WidgetCategoryStyle.tileTilt(day: dayNum)))
                    .shadow(color: shadowBase.opacity(0.28), radius: 4.5, x: 0, y: 2.5)
            }
            .frame(maxWidth: .infinity, maxHeight: .infinity)
            .overlay(alignment: .bottomTrailing) {
                HStack(spacing: 1.5) {
                    if summary.isAllDone {
                        Image(systemName: "checkmark")
                            .font(.system(size: 6.5, weight: .bold))
                            .foregroundStyle(WidgetPalette.holidayOff)
                    }
                    Text(verbatim: "\(dayNum)")
                        .font(.system(size: 8.8, weight: .bold, design: .rounded))
                        .monospacedDigit()
                        .foregroundStyle(pillFg)
                }
                .padding(.horizontal, 3.5)
                .frame(minWidth: 15, minHeight: 13.5)
                .background(Capsule(style: .continuous).fill(pillBg))
                .overlay(
                    Capsule(style: .continuous)
                        .stroke(isToday ? WidgetPalette.ink : Color.black.opacity(0.06), lineWidth: 0.5)
                )
                .shadow(color: Color.black.opacity(0.14), radius: 2.5, x: 0, y: 1.2)
                .padding(.trailing, 1)
                .padding(.bottom, 1)
            }
            .overlay(alignment: .topTrailing) {
                if let badge {
                    HolidayCornerBadge(text: badge, floating: true, size: 13, fontSize: 8)
                        .padding(.top, 1)
                        .padding(.trailing, 1)
                }
            }
        } else {
            let weekday = cal.component(.weekday, from: date)
            let isWeekend = weekday == 1 || weekday == 7
            let isOff = badge == "休"
            let isWork = badge == "班"
            let sub = subLabel(info: info)

            let numColor: Color = {
                if !inMonth { return WidgetPalette.faintInk }
                if isToday { return WidgetPalette.paper }
                if isWork { return WidgetPalette.ink }
                if isWeekend && !isOff { return WidgetPalette.weekendInk(display.weekend) }
                return WidgetPalette.ink
            }()
            let numWeight: Font.Weight = {
                if isToday || isWork { return .semibold }
                return .medium
            }()

            ZStack {
                if inMonth {
                    if isOff {
                        RoundedRectangle(cornerRadius: 8, style: .continuous)
                            .fill(WidgetPalette.holidayOff.opacity(0.065))
                    } else if isWork {
                        RoundedRectangle(cornerRadius: 8, style: .continuous)
                            .fill(WidgetPalette.holidayWork.opacity(0.045))
                            .overlay(
                                RoundedRectangle(cornerRadius: 8, style: .continuous)
                                    .stroke(WidgetPalette.holidayWork.opacity(0.20), lineWidth: 0.6)
                            )
                    }
                }

                VStack(spacing: compactRow ? 0.5 : 1) {
                    if isToday {
                        Text(verbatim: "\(dayNum)")
                            .font(.system(size: compactRow ? 12.5 : 13.5, weight: .semibold, design: .rounded))
                            .monospacedDigit()
                            .foregroundStyle(WidgetPalette.paper)
                            .frame(width: compactRow ? 22 : 24, height: compactRow ? 22 : 24)
                            .background(Circle().fill(WidgetPalette.ink))
                    } else {
                        Text(verbatim: "\(dayNum)")
                            .font(.system(size: compactRow ? 13.5 : 14.5, weight: numWeight, design: .rounded))
                            .monospacedDigit()
                            .foregroundStyle(numColor)
                    }

                    if inMonth, let sub {
                        Text(sub.text)
                            .font(.system(size: 8, weight: sub.bold ? .semibold : .medium))
                            .foregroundStyle(sub.color)
                            .lineLimit(1)
                            .minimumScaleFactor(0.75)
                    } else if isToday {
                        Text("今天")
                            .font(.system(size: 8, weight: .semibold))
                            .foregroundStyle(WidgetPalette.ink)
                            .lineLimit(1)
                    }
                }
            }
            .frame(maxWidth: .infinity, maxHeight: .infinity)
            .overlay(alignment: .topTrailing) {
                if let badge {
                    HolidayCornerBadge(text: badge, floating: isToday, size: 12.5, fontSize: 7.8)
                        .padding(.top, 1.5)
                        .padding(.trailing, 1.5)
                }
            }
        }
    }

    private func subLabel(info: DayCalendarInfo) -> (text: String, color: Color, bold: Bool)? {
        if showFestival, let festival = info.festivalName {
            return (festival, WidgetPalette.holidayOff, true)
        }
        guard showLunar else { return nil }
        if let term = info.solarTerm {
            return (term, WidgetPalette.accent, false)
        }
        if let lunar = info.lunarShort {
            return (lunar, WidgetPalette.mutedLight, false)
        }
        return nil
    }
}

// MARK: - 中号桌面小组件（拟物化双栏台历：左方案 A 紧凑月历 + 右今日台历面）

struct MediumDeskCalendarWidget: View {
    let day: Date
    let displayedMonth: Date
    let snapshot: WidgetSnapshot

    private let cal = DayCalc.calendar

    var body: some View {
        let month = DayCalc.startOfMonth(displayedMonth)
        let isCurrentMonth = cal.isDate(month, equalTo: day, toGranularity: .month)
        let info = ChineseCalendar.info(on: day)

        DeskCalendarShell(ringCount: 11, compact: true) {
            HStack(alignment: .top, spacing: 11) {
                // 左栏：月份 + 紧凑切月按钮 + 方案 A 月历（含休/班角标与待办色点）
                VStack(alignment: .leading, spacing: 3) {
                    HStack(alignment: .center, spacing: 3) {
                        HStack(alignment: .firstTextBaseline, spacing: 3) {
                            Text(DayFormatters.monthTitle.string(from: month))
                                .font(.system(size: 13.5, weight: .bold, design: .rounded))
                                .foregroundStyle(WidgetPalette.ink)
                                .contentTransition(.numericText())
                            Text(verbatim: "\(cal.component(.year, from: month))")
                                .font(.system(size: 11.5, weight: .medium, design: .rounded))
                                .foregroundStyle(WidgetPalette.mutedLight)
                                .contentTransition(.numericText())
                        }
                        Spacer(minLength: 2)
                        HStack(spacing: 3) {
                            if !isCurrentMonth {
                                Button(intent: ResetWidgetMonthIntent()) {
                                    Text("今")
                                        .font(.system(size: 8.5, weight: .semibold))
                                        .foregroundStyle(WidgetPalette.ink)
                                        .frame(width: 17, height: 17)
                                        .background(Circle().fill(Color(hex: 0xf1f2f5)))
                                }
                                .buttonStyle(.plain)
                            }
                            Button(intent: ShiftWidgetMonthIntent(delta: -1)) {
                                Image(systemName: "chevron.left")
                                    .font(.system(size: 8, weight: .semibold))
                                    .foregroundStyle(WidgetPalette.muted)
                                    .frame(width: 17, height: 17)
                                    .background(Circle().fill(Color(hex: 0xf3f4f7)))
                            }
                            .buttonStyle(.plain)
                            Button(intent: ShiftWidgetMonthIntent(delta: 1)) {
                                Image(systemName: "chevron.right")
                                    .font(.system(size: 8, weight: .semibold))
                                    .foregroundStyle(WidgetPalette.muted)
                                    .frame(width: 17, height: 17)
                                    .background(Circle().fill(Color(hex: 0xf3f4f7)))
                            }
                            .buttonStyle(.plain)
                        }
                    }
                    CompactDeskMonthGrid(
                        month: month,
                        today: day,
                        snapshot: snapshot,
                        showCornerText: true
                    )
                }
                .frame(width: 182)

                // 实体纸面竖分割线
                Rectangle()
                    .fill(Color.black.opacity(0.065))
                    .frame(width: 0.7)
                    .padding(.vertical, 3)

                // 右栏：今日大字台历卡 + 节假日/补班胶囊 + 首条待办预览
                VStack(alignment: .leading, spacing: 2.5) {
                    HStack(alignment: .center, spacing: 4) {
                        Text(WidgetFormat.weekday.string(from: day))
                            .font(.system(size: 11, weight: .semibold))
                            .foregroundStyle(WidgetPalette.muted)
                        Spacer(minLength: 0)
                        if let badge = info.badge {
                            HolidayCornerBadge(text: badge, floating: false, size: 15, fontSize: 9)
                        }
                    }

                    Text(verbatim: "\(cal.component(.day, from: day))")
                        .font(.system(size: 36, weight: .bold, design: .rounded))
                        .monospacedDigit()
                        .foregroundStyle(WidgetPalette.ink)
                        .padding(.vertical, -5)

                    if let lunar = info.lunarFull {
                        Text(lunar)
                            .font(.system(size: 10, weight: .medium))
                            .foregroundStyle(WidgetPalette.muted)
                            .lineLimit(1)
                            .minimumScaleFactor(0.8)
                    }

                    HStack(spacing: 4) {
                        if let holiday = info.holiday {
                            let label = holiday.isWork ? "\(holiday.name)·班" : holiday.name
                            let color = holiday.isWork ? WidgetPalette.holidayWork : WidgetPalette.holidayOff
                            Text(label)
                                .font(.system(size: 9, weight: .semibold))
                                .foregroundStyle(color)
                                .padding(.horizontal, 5.5)
                                .padding(.vertical, 1.5)
                                .background(Capsule().fill(color.opacity(0.14)))
                                .lineLimit(1)
                        }
                        if let term = info.solarTerm, !(info.holiday?.name.contains(term) ?? false) {
                            Text(term)
                                .font(.system(size: 9.5, weight: .semibold))
                                .foregroundStyle(WidgetPalette.accent)
                                .lineLimit(1)
                        }
                    }
                    .padding(.top, 1)

                    Spacer(minLength: 0)

                    if let first = snapshot.todayItems.first {
                        HStack(spacing: 4) {
                            RoundedRectangle(cornerRadius: 1.5)
                                .fill(WidgetCategoryStyle.gradient(for: first.category).first ?? WidgetPalette.accent)
                                .frame(width: 2.5, height: 11)
                            Text(first.title)
                                .font(.system(size: 9.5, weight: .medium))
                                .foregroundStyle(first.done ? WidgetPalette.mutedLight : WidgetPalette.ink)
                                .strikethrough(first.done)
                                .lineLimit(1)
                            if snapshot.todayItems.count > 1 {
                                Text("+\(snapshot.todayItems.count - 1)")
                                    .font(.system(size: 8.5, weight: .semibold, design: .rounded))
                                    .foregroundStyle(WidgetPalette.muted)
                            }
                        }
                    }
                }
                .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .topLeading)
            }
            .padding(.top, 13.5)
            .padding(.horizontal, 12)
            .padding(.bottom, 8)
        }
        .padding(.horizontal, 9)
        .padding(.top, 4)
        .padding(.bottom, 6)
    }
}

// MARK: - 小号桌面小组件（迷你拟物化螺旋装订台历）

struct SmallDeskCalendarWidget: View {
    let day: Date
    let snapshot: WidgetSnapshot

    private let cal = DayCalc.calendar

    var body: some View {
        let month = DayCalc.startOfMonth(day)
        let todayInfo = ChineseCalendar.info(on: day)

        DeskCalendarShell(ringCount: 7, compact: true) {
            VStack(alignment: .leading, spacing: 3) {
                HStack(alignment: .center, spacing: 4) {
                    HStack(alignment: .firstTextBaseline, spacing: 3) {
                        Text(DayFormatters.monthTitle.string(from: month))
                            .font(.system(size: 12.5, weight: .bold, design: .rounded))
                            .foregroundStyle(WidgetPalette.ink)
                        Text(verbatim: "\(cal.component(.year, from: month))")
                            .font(.system(size: 10.5, weight: .medium, design: .rounded))
                            .foregroundStyle(WidgetPalette.mutedLight)
                    }
                    Spacer(minLength: 0)
                    if let badge = todayInfo.badge {
                        HolidayCornerBadge(text: badge, floating: false, size: 13.5, fontSize: 8)
                    }
                }
                .padding(.horizontal, 1)

                CompactDeskMonthGrid(
                    month: month,
                    today: day,
                    snapshot: snapshot,
                    showCornerText: false
                )
            }
            .padding(.top, 13)
            .padding(.horizontal, 9)
            .padding(.bottom, 7)
        }
        .padding(.horizontal, 7)
        .padding(.top, 4)
        .padding(.bottom, 6)
    }
}

/// 中/小号台历共用的紧凑方案 A 月历网格。
private struct CompactDeskMonthGrid: View {
    let month: Date
    let today: Date
    let snapshot: WidgetSnapshot
    let showCornerText: Bool

    private let cal = DayCalc.calendar

    var body: some View {
        let cells = DayCalc.gridDays(for: month, sundayFirst: snapshot.display.sundayFirst)
        let rowCount = max(1, cells.count / 7)
        let currentMonthDays = cells.filter { cal.isDate($0, equalTo: month, toGranularity: .month) }
        let infos = Dictionary(uniqueKeysWithValues: currentMonthDays.map { d -> (String, DayCalendarInfo) in
            let start = DayCalc.startOfDay(d)
            return (WidgetSync.dayKey(for: start), ChineseCalendar.info(on: start))
        })

        VStack(spacing: 1.5) {
            HStack(spacing: 1) {
                ForEach(snapshot.display.weekdays, id: \.self) { w in
                    Text(w)
                        .font(.system(size: showCornerText ? 7.5 : 7, weight: .medium))
                        .foregroundStyle(WidgetPalette.mutedLight)
                        .frame(maxWidth: .infinity)
                }
            }

            VStack(spacing: 1) {
                ForEach(0..<rowCount, id: \.self) { row in
                    HStack(spacing: 1) {
                        ForEach(0..<7, id: \.self) { col in
                            let index = row * 7 + col
                            if index < cells.count {
                                let cellDate = cells[index]
                                let start = DayCalc.startOfDay(cellDate)
                                let inMonth = cal.isDate(start, equalTo: month, toGranularity: .month)
                                let key = WidgetSync.dayKey(for: start)
                                let info = inMonth ? (infos[key] ?? DayCalendarInfo()) : DayCalendarInfo()
                                let isToday = inMonth && cal.isDate(start, inSameDayAs: today)
                                let summary = inMonth ? snapshot.daySummaries[key] : nil
                                let badge = inMonth ? info.badge : nil
                                let isOff = badge == "休"
                                let isWork = badge == "班"
                                let weekday = cal.component(.weekday, from: start)
                                let isWeekend = weekday == 1 || weekday == 7

                                let numColor: Color = {
                                    if isToday { return WidgetPalette.paper }
                                    if !inMonth { return WidgetPalette.faintInk }
                                    if isWork { return WidgetPalette.ink }
                                    if isWeekend && !isOff { return WidgetPalette.weekendInk(snapshot.display.weekend) }
                                    return WidgetPalette.ink
                                }()

                                ZStack {
                                    if isToday {
                                        Circle()
                                            .fill(WidgetPalette.ink)
                                            .frame(width: showCornerText ? 14 : 13, height: showCornerText ? 14 : 13)
                                    } else if isOff {
                                        RoundedRectangle(cornerRadius: 4, style: .continuous)
                                            .fill(WidgetPalette.holidayOff.opacity(0.11))
                                    } else if isWork {
                                        RoundedRectangle(cornerRadius: 4, style: .continuous)
                                            .fill(WidgetPalette.holidayWork.opacity(0.08))
                                            .overlay(
                                                RoundedRectangle(cornerRadius: 4, style: .continuous)
                                                    .stroke(WidgetPalette.holidayWork.opacity(0.32), lineWidth: 0.6)
                                            )
                                    }

                                    Text(verbatim: !inMonth && snapshot.display.hideAdjacent ? "" : "\(cal.component(.day, from: cellDate))")
                                        .font(.system(size: showCornerText ? 8.5 : 8, weight: (isToday || isWork) ? .bold : .medium, design: .rounded))
                                        .monospacedDigit()
                                        .foregroundStyle(numColor)
                                }
                                .frame(maxWidth: .infinity, maxHeight: .infinity)
                                .overlay(alignment: .topTrailing) {
                                    if showCornerText, let badge {
                                        Text(badge)
                                            .font(.system(size: 5.5, weight: .bold))
                                            .foregroundStyle(isWork ? WidgetPalette.holidayWork : WidgetPalette.holidayOff)
                                            .padding(.trailing, 1)
                                    }
                                }
                                .overlay(alignment: .bottom) {
                                    if !isToday, let summary {
                                        Circle()
                                            .fill(WidgetCategoryStyle.gradient(for: summary.category).first ?? WidgetPalette.accent)
                                            .frame(width: 2.6, height: 2.6)
                                            .padding(.bottom, 0.5)
                                    }
                                }
                            }
                        }
                    }
                    .frame(maxHeight: .infinity)
                }
            }
            .frame(maxHeight: .infinity)
        }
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
        if let holiday = info.holiday {
            return "\(base) · \(holiday.name)\(holiday.isWork ? "班" : "休")"
        }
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
            if let holiday = info.holiday {
                return holiday.isWork ? "补班" : String(holiday.name.prefix(3))
            }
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
