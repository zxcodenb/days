import SwiftUI

struct MonthGridCard: View {
    let month: Date
    let selectedDay: Date
    let marks: [Date: [TodoCategory]]
    let showLunar: Bool
    let onSelect: (Date) -> Void

    private let weekdays = ["一", "二", "三", "四", "五", "六", "日"]
    private let columns = Array(repeating: GridItem(.flexible(), spacing: 7), count: 7)

    var body: some View {
        let cal = DayCalc.calendar
        let days = DayCalc.daysInMonth(month)
        let leading = DayCalc.leadingEmptyDays(month)
        // 固定 6 行（42 格），大月小月卡片尺寸一致。
        let trailing = max(0, 42 - leading - days.count)
        let cells: [Date?] = Array(repeating: nil, count: leading) + days.map { Optional($0) } + Array(repeating: nil, count: trailing)
        let today = DayCalc.startOfDay(Date())
        let infos = Dictionary(uniqueKeysWithValues: days.map { day in
            (cal.startOfDay(for: day), ChineseCalendar.info(on: day))
        })

        VStack(spacing: 10) {
            HStack(spacing: 0) {
                ForEach(weekdays, id: \.self) { weekday in
                    Text(weekday)
                        .font(.system(size: 13, weight: .semibold))
                        .foregroundStyle(Color(white: 0.28).opacity(0.72))
                        .frame(maxWidth: .infinity)
                }
            }
            .padding(.bottom, 2)

            LazyVGrid(columns: columns, spacing: 7) {
                ForEach(Array(cells.enumerated()), id: \.offset) { _, day in
                    if let day {
                        let dayStart = cal.startOfDay(for: day)
                        DayCell(
                            day: cal.component(.day, from: day),
                            info: infos[dayStart] ?? DayCalendarInfo(),
                            showLunar: showLunar,
                            marks: marks[dayStart] ?? [],
                            isSelected: cal.isDate(dayStart, inSameDayAs: selectedDay),
                            isToday: cal.isDate(dayStart, inSameDayAs: today)
                        )
                        .contentShape(Rectangle())
                        .onTapGesture {
                            onSelect(dayStart)
                        }
                    } else {
                        Color.clear
                            .aspectRatio(1.06, contentMode: .fit)
                    }
                }
            }
        }
        .padding(.horizontal, 12)
        .padding(.vertical, 14)
        .glassCard(cornerRadius: 30, material: false)
    }
}

struct DayCell: View {
    let day: Int
    let info: DayCalendarInfo
    let showLunar: Bool
    let marks: [TodoCategory]
    let isSelected: Bool
    let isToday: Bool

    private var hasItems: Bool { !marks.isEmpty }

    /// 格子小字：节气 > 节假日名 > 农历日（受设置开关控制）。
    private var cellText: String? {
        if let solarTerm = info.solarTerm { return solarTerm }
        if let holiday = info.holiday { return holiday.name }
        return showLunar ? info.lunarShort : nil
    }

    private var hasSubtitle: Bool { cellText != nil || info.badge != nil }

    var body: some View {
        let cell = ZStack {
            RoundedRectangle(cornerRadius: 13, style: .continuous)
                .fill(background)
                .overlay(
                    RoundedRectangle(cornerRadius: 13, style: .continuous)
                        .strokeBorder(stroke, lineWidth: isSelected || isToday ? 1.5 : 1)
                )

            VStack(spacing: 1) {
                Text("\(day)")
                    .font(.system(size: 15.5, weight: hasItems || isSelected ? .semibold : .medium, design: .rounded))
                    .foregroundStyle(foreground)
                if hasSubtitle {
                    HStack(spacing: 2) {
                        if let text = cellText {
                            Text(text)
                                .font(.system(size: 8.5, weight: .medium))
                                .foregroundStyle(subtitleColor)
                                .lineLimit(1)
                                .minimumScaleFactor(0.75)
                        }
                        if let badge = info.badge {
                            Text(badge)
                                .font(.system(size: 7, weight: .heavy))
                                .foregroundStyle(.white)
                                .frame(width: 11, height: 11)
                                .background(RoundedRectangle(cornerRadius: 3.5, style: .continuous).fill(badgeColor))
                        }
                    }
                    .frame(height: 11)
                    .padding(.horizontal, 2)
                }
            }

            if hasItems {
                HStack(spacing: 2.5) {
                    ForEach(Array(marks.prefix(2).enumerated()), id: \.offset) { _, category in
                        Circle()
                            .fill(isSelected ? Color.white.opacity(0.95) : category.tint)
                            .frame(width: 4.5, height: 4.5)
                    }
                }
                .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .topLeading)
                .padding(4.5)
            }
        }
        .aspectRatio(1.06, contentMode: .fit)

        // 普通格子不加阴影，减少每帧阴影绘制开销。
        if isSelected || hasItems {
            cell.shadow(
                color: isSelected ? Palette.accent.opacity(0.35) : Color.black.opacity(0.10),
                radius: isSelected ? 8 : 4,
                y: 2
            )
        } else {
            cell
        }
    }

    private var subtitleColor: Color {
        if isSelected { return Color.white.opacity(0.92) }
        if info.solarTerm != nil { return Palette.accentDeep }
        if let holiday = info.holiday {
            return holiday.isWork ? Palette.workInk : Palette.offInk
        }
        return Color(white: 0.46)
    }

    private var badgeColor: Color {
        (info.holiday?.isWork ?? false) ? Palette.workBadge : Palette.offBadge
    }

    private var background: AnyShapeStyle {
        if isSelected {
            return AnyShapeStyle(LinearGradient(
                colors: [Palette.accent, Palette.accentDeep],
                startPoint: .topLeading,
                endPoint: .bottomTrailing
            ))
        }
        if hasItems {
            return AnyShapeStyle(LinearGradient(
                colors: [Color.white.opacity(0.95), Color.white.opacity(0.72)],
                startPoint: .top,
                endPoint: .bottom
            ))
        }
        return AnyShapeStyle(Color.white.opacity(0.34))
    }

    private var stroke: AnyShapeStyle {
        if isSelected { return AnyShapeStyle(Color.white.opacity(0.55)) }
        if isToday { return AnyShapeStyle(Palette.accent) }
        if hasItems { return AnyShapeStyle(Color.white.opacity(0.9)) }
        return AnyShapeStyle(Color.white.opacity(0.35))
    }

    private var foreground: Color {
        if isSelected { return .white }
        if isToday { return Palette.accentDeep }
        return hasItems ? Color(white: 0.14) : Color(white: 0.32)
    }
}
