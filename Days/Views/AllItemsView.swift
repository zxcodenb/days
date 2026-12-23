import SwiftUI

struct AllItemsView: View {
    @Environment(TodoStore.self) private var store
    let openEditor: (EditorRoute) -> Void
    let goToDay: (Date) -> Void

    @State private var focusedItemID: UUID?
    @State private var dragX: CGFloat = 0
    @State private var horizontalDrag = false
    @State private var lastHapticStep = 0

    private let cardOffscreen: CGFloat = 260
    private let cardSpring = Animation.spring(response: 0.42, dampingFraction: 0.85)

    private var today: Date { DayCalc.startOfDay(Date()) }

    private var cardItems: [TodoItem] {
        store.items.sorted { $0.date < $1.date }
    }

    private var currentIndex: Int {
        if let id = focusedItemID, let index = cardItems.firstIndex(where: { $0.id == id }) {
            return index
        }
        if let index = cardItems.firstIndex(where: { !$0.isDone && $0.date >= today }) {
            return index
        }
        return 0
    }

    private var currentItem: TodoItem? {
        cardItems.indices.contains(currentIndex) ? cardItems[currentIndex] : nil
    }

    private var currentDay: Date {
        currentItem.map { DayCalc.startOfDay($0.date) } ?? today
    }

    private var weekDays: [Date] {
        let cal = DayCalc.calendar
        return (0..<7).compactMap { cal.date(byAdding: .day, value: $0, to: today) }
    }

    private var monthItems: [TodoItem] { store.items(inMonthOf: today) }
    private var monthPending: Int { monthItems.filter { !$0.isDone }.count }
    private var monthDone: Int { monthItems.filter(\.isDone).count }

    private var todayItems: [TodoItem] { store.items(on: today) }
    private var todayPending: Int { todayItems.filter { !$0.isDone }.count }

    private var upcomingItems: [TodoItem] {
        let cal = DayCalc.calendar
        let tomorrow = cal.date(byAdding: .day, value: 1, to: today) ?? today
        return store.items.filter { !$0.isDone && $0.date >= tomorrow }
    }

    private var upcomingText: String {
        guard let nearest = upcomingItems.map(\.date).min() else { return "暂无安排" }
        return "最近 " + DayFormatters.monthDay.string(from: nearest)
    }

    private var grouped: [(day: Date, items: [TodoItem])] {
        let cal = DayCalc.calendar
        let dict = Dictionary(grouping: store.items) { cal.startOfDay(for: $0.date) }
        return dict.keys.sorted().map { key in
            (key, (dict[key] ?? []).sorted(by: TodoItem.displaySort))
        }
    }

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 0) {
                header
                    .padding(.horizontal, 20)
                    .padding(.top, 6)
                heroSection
                    .padding(.top, 16)
                weekRuler
                    .padding(.horizontal, 20)
                    .padding(.top, 12)
                panel
                    .padding(.top, 18)
            }
        }
        .scrollIndicators(.hidden)
        .background(WarmPageBackground())
    }

    // MARK: - Header

    private var header: some View {
        HStack(alignment: .top) {
            VStack(alignment: .leading, spacing: 2) {
                Text("待办")
                    .font(.system(size: 30, weight: .bold, design: .rounded))
                    .foregroundStyle(.white)
                Text("共 \(store.items.count) 项 · 已完成 \(store.doneCount)")
                    .font(.system(size: 13, weight: .medium))
                    .foregroundStyle(.white.opacity(0.75))
            }
            Spacer()
            Button {
                goToToday()
            } label: {
                Image(systemName: "calendar")
                    .font(.system(size: 17, weight: .semibold))
                    .foregroundStyle(.white)
                    .frame(width: 42, height: 42)
                    .contentShape(Circle())
            }
            .buttonStyle(.plain)
            .glassCapsule()
            .accessibilityLabel("回到今天")
        }
    }

    // MARK: - Hero card stack

    private var visibleIndices: [Int] {
        guard !cardItems.isEmpty else { return [] }
        let lower = max(0, currentIndex - 1)
        let upper = min(cardItems.count - 1, currentIndex + 1)
        return Array(lower...upper)
    }

    private var heroSection: some View {
        ZStack {
            heroBackCard(WarmPalette.backGreen, rotation: 12, x: 44, y: 10)
            heroBackCard(WarmPalette.backBlue, rotation: -12, x: -44, y: 10)
            heroBackCard(WarmPalette.backYellow, rotation: 6, x: 24, y: 6)
            heroBackCard(WarmPalette.backLilac, rotation: -6, x: -24, y: 6)

            if cardItems.isEmpty {
                heroEmptyCard
            } else {
                ForEach(Array(cardItems.enumerated()), id: \.element.id) { index, item in
                    if visibleIndices.contains(index) {
                        let rel = index - currentIndex
                        let isCurrent = rel == 0
                        heroCard(item) {
                            openEditor(.edit(item))
                        }
                        .offset(x: isCurrent ? dragX : CGFloat(rel) * cardOffscreen + dragX)
                        .scaleEffect(isCurrent ? 1 : 0.94)
                        .rotationEffect(.degrees(isCurrent ? Double(dragX) / 28 : Double(rel) * 6))
                        .opacity(isCurrent ? 1 : 0)
                        .zIndex(isCurrent ? 1 : 0)
                        .allowsHitTesting(isCurrent)
                    }
                }
            }
        }
        .frame(maxWidth: .infinity)
        .frame(height: 264)
        .contentShape(Rectangle())
        .simultaneousGesture(cardDragGesture)
    }

    private var cardDragGesture: some Gesture {
        DragGesture(minimumDistance: 8)
            .onChanged { value in
                let dx = value.translation.width
                let dy = value.translation.height
                guard abs(dx) > abs(dy) else { return }
                if !horizontalDrag {
                    horizontalDrag = true
                    Haptics.prepare()
                }
                let canMove = dx < 0 ? currentIndex < cardItems.count - 1 : currentIndex > 0
                dragX = canMove ? dx : dx * 0.28
                // 每滑过 45pt 给一次轻微刻度震动。
                let step = Int(abs(dragX) / 45)
                if step != lastHapticStep {
                    if step > 0, step > lastHapticStep {
                        Haptics.selection()
                    }
                    lastHapticStep = step
                }
            }
            .onEnded { value in
                guard horizontalDrag else { return }
                horizontalDrag = false
                lastHapticStep = 0
                handleCardDragEnd(value)
            }
    }

    private func handleCardDragEnd(_ value: DragGesture.Value) {
        let dx = value.translation.width
        let predicted = value.predictedEndTranslation.width
        let threshold: CGFloat = 50
        let goNext = (dx < -threshold || predicted < -130) && currentIndex < cardItems.count - 1
        let goPrev = (dx > threshold || predicted > 130) && currentIndex > 0
        guard goNext || goPrev else {
            withAnimation(cardSpring) { dragX = 0 }
            return
        }
        let delta = goNext ? 1 : -1
        let nextID = cardItems[currentIndex + delta].id
        Haptics.light()
        // 旧卡沿拖动方向滑出，新卡从另一侧滑入；ForEach 用 item.id 保持视图身份，属性平滑过渡。
        withAnimation(cardSpring) {
            focusedItemID = nextID
            dragX = 0
        }
    }

    private func jumpToDay(_ day: Date) {
        let cal = DayCalc.calendar
        guard let item = cardItems.first(where: { cal.isDate($0.date, inSameDayAs: day) }) else { return }
        withAnimation(.snappy(duration: 0.25)) { focusedItemID = item.id }
    }

    private func goToToday() {
        let cal = DayCalc.calendar
        if let item = cardItems.first(where: { cal.isDate($0.date, inSameDayAs: today) }) {
            withAnimation(.snappy(duration: 0.25)) { focusedItemID = item.id }
        } else if let item = cardItems.first(where: { !$0.isDone && $0.date >= today }) ?? cardItems.first {
            withAnimation(.snappy(duration: 0.25)) { focusedItemID = item.id }
        }
    }

    private func heroBackCard(_ color: Color, rotation: Double, x: CGFloat, y: CGFloat) -> some View {
        RoundedRectangle(cornerRadius: 26, style: .continuous)
            .fill(color)
            .frame(width: 226, height: 200)
            .rotationEffect(.degrees(rotation))
            .offset(x: x + dragX * 0.06, y: y)
            .shadow(color: .black.opacity(0.10), radius: 10, y: 5)
    }

    private func heroCard(_ item: TodoItem, onTap: @escaping () -> Void) -> some View {
        VStack(spacing: 8) {
            Text(item.category.emoji)
                .font(.system(size: 25))
                .frame(width: 50, height: 50)
                .background {
                    RoundedRectangle(cornerRadius: 15, style: .continuous)
                        .fill(Color.white)
                        .shadow(color: .black.opacity(0.12), radius: 8, y: 3)
                }
                .padding(.top, 4)

            Text(item.title)
                .font(.system(size: 17, weight: .semibold))
                .foregroundStyle(WarmPalette.ink)
                .strikethrough(item.isDone, color: WarmPalette.inkSoft)
                .lineLimit(2)
                .multilineTextAlignment(.center)

            Text(DayFormatters.dayTitle.string(from: item.date))
                .font(.system(size: 12.5, weight: .medium))
                .foregroundStyle(WarmPalette.inkSoft)

            DottedLine()
                .stroke(Color.black.opacity(0.14), style: StrokeStyle(lineWidth: 1, dash: [4, 4]))
                .frame(height: 1)
                .padding(.vertical, 3)

            HStack(alignment: .lastTextBaseline) {
                Text(item.timeText)
                    .font(.system(size: 26, weight: .bold, design: .rounded))
                    .foregroundStyle(WarmPalette.ink)
                Spacer()
                Button {
                    withAnimation(.snappy(duration: 0.2)) { store.toggleDone(item) }
                } label: {
                    Image(systemName: item.isDone ? "checkmark.circle.fill" : "circle")
                        .font(.system(size: 25, weight: .medium))
                        .foregroundStyle(item.isDone ? Palette.accent : WarmPalette.inkSoft.opacity(0.55))
                        .contentShape(Circle())
                }
                .buttonStyle(.plain)
            }

            HStack(spacing: 5) {
                Text(item.category.title)
                if item.hasReminder {
                    Image(systemName: "bell.fill")
                        .font(.system(size: 9, weight: .semibold))
                }
                Text("·")
                Text(item.isDone ? "已完成" : "待完成")
                Spacer()
            }
            .font(.system(size: 12, weight: .medium))
            .foregroundStyle(WarmPalette.inkSoft)
        }
        .padding(.horizontal, 18)
        .padding(.vertical, 16)
        .frame(width: 236)
        .background {
            let shape = RoundedRectangle(cornerRadius: 28, style: .continuous)
            shape
                .fill(LinearGradient(
                    colors: [WarmPalette.cardTop, WarmPalette.cardBottom],
                    startPoint: .top,
                    endPoint: .bottom
                ))
                .overlay(shape.strokeBorder(Color.white.opacity(0.85), lineWidth: 1))
        }
        .shadow(color: .black.opacity(0.22), radius: 22, y: 12)
        .contentShape(RoundedRectangle(cornerRadius: 28, style: .continuous))
        .onTapGesture(perform: onTap)
    }

    private var heroEmptyCard: some View {
        VStack(spacing: 10) {
            Image(systemName: "calendar.badge.plus")
                .font(.system(size: 28, weight: .medium))
                .foregroundStyle(WarmPalette.inkSoft.opacity(0.7))
                .padding(.top, 6)
            Text("没有待办")
                .font(.system(size: 16, weight: .semibold))
                .foregroundStyle(WarmPalette.ink)
            Text(DayFormatters.dayTitle.string(from: today))
                .font(.system(size: 12.5, weight: .medium))
                .foregroundStyle(WarmPalette.inkSoft)
            Button {
                openEditor(.new(defaultDate: DayCalc.defaultDate(for: today)))
            } label: {
                Text("添加待办")
                    .font(.system(size: 14, weight: .semibold))
                    .foregroundStyle(.white)
                    .padding(.horizontal, 16)
                    .padding(.vertical, 8)
                    .background(Capsule().fill(Palette.accent))
            }
            .buttonStyle(.plain)
            .padding(.top, 4)
        }
        .padding(.horizontal, 18)
        .padding(.vertical, 18)
        .frame(width: 236)
        .background {
            let shape = RoundedRectangle(cornerRadius: 28, style: .continuous)
            shape
                .fill(LinearGradient(
                    colors: [WarmPalette.cardTop, WarmPalette.cardBottom],
                    startPoint: .top,
                    endPoint: .bottom
                ))
                .overlay(shape.strokeBorder(Color.white.opacity(0.85), lineWidth: 1))
        }
        .shadow(color: .black.opacity(0.22), radius: 22, y: 12)
    }

    // MARK: - Week ruler

    private var weekRuler: some View {
        let cal = DayCalc.calendar
        return HStack(spacing: 4) {
            ForEach(weekDays, id: \.self) { day in
                let selected = cal.isDate(day, inSameDayAs: currentDay)
                let hasItems = !store.items(on: day).isEmpty
                Button {
                    jumpToDay(day)
                } label: {
                    VStack(spacing: 3) {
                        Rectangle()
                            .fill(Color.white.opacity(selected ? 0.9 : 0.35))
                            .frame(width: 1.5, height: selected ? 10 : 6)
                        Text(weekdayText(day))
                            .font(.system(size: 10, weight: .semibold))
                            .foregroundStyle(.white.opacity(selected ? 0.95 : 0.6))
                        Text("\(cal.component(.day, from: day))")
                            .font(.system(size: 15, weight: .bold, design: .rounded))
                            .foregroundStyle(.white.opacity(selected ? 1 : 0.75))
                        Circle()
                            .fill(hasItems ? Color.white.opacity(selected ? 0.95 : 0.6) : Color.clear)
                            .frame(width: 4, height: 4)
                    }
                    .frame(maxWidth: .infinity)
                    .padding(.vertical, 5)
                    .background {
                        if selected {
                            RoundedRectangle(cornerRadius: 12, style: .continuous)
                                .fill(Color.white.opacity(0.16))
                        }
                    }
                    .overlay(alignment: .bottom) {
                        if selected {
                            Capsule()
                                .fill(WarmPalette.red)
                                .frame(width: 2.5, height: 14)
                                .offset(y: 6)
                        }
                    }
                }
                .buttonStyle(.plain)
            }
        }
        .padding(.bottom, 6)
    }

    private func weekdayText(_ date: Date) -> String {
        let index = DayCalc.calendar.component(.weekday, from: date) - 1
        return ["日", "一", "二", "三", "四", "五", "六"][index]
    }

    // MARK: - Panel

    private var panel: some View {
        VStack(alignment: .leading, spacing: 14) {
            Capsule()
                .fill(Color.black.opacity(0.15))
                .frame(width: 36, height: 5)
                .frame(maxWidth: .infinity)
                .padding(.top, 10)

            monthSummary
            statsBar
            metricCards

            if store.items.isEmpty {
                emptyState
            } else {
                groupsList
            }
        }
        .padding(.horizontal, 16)
        .padding(.bottom, 120)
        .frame(maxWidth: .infinity, alignment: .leading)
        .background {
            UnevenRoundedRectangle(topLeadingRadius: 34, topTrailingRadius: 34, style: .continuous)
                .fill(LinearGradient(
                    colors: [WarmPalette.panelTop, WarmPalette.panelBottom],
                    startPoint: .top,
                    endPoint: .bottom
                ))
                .ignoresSafeArea(edges: .bottom)
        }
    }

    private var monthSummary: some View {
        VStack(alignment: .leading, spacing: 2) {
            Text(DayCalc.monthTitle(today))
                .font(.system(size: 13, weight: .semibold))
                .foregroundStyle(WarmPalette.inkSoft)
            HStack(alignment: .firstTextBaseline, spacing: 4) {
                Text("\(monthItems.count)")
                    .font(.system(size: 30, weight: .bold, design: .rounded))
                    .foregroundStyle(WarmPalette.ink)
                Text("项待办")
                    .font(.system(size: 15, weight: .semibold))
                    .foregroundStyle(WarmPalette.ink)
                Spacer()
                Text("已完成 \(monthDone)")
                    .font(.system(size: 13, weight: .medium))
                    .foregroundStyle(WarmPalette.inkSoft)
            }
        }
    }

    private var statsBar: some View {
        HStack(spacing: 0) {
            VStack(alignment: .leading, spacing: 2) {
                Text("已完成")
                    .font(.system(size: 11, weight: .semibold))
                    .foregroundStyle(Palette.accentDeep.opacity(0.75))
                Text("\(monthDone) 项")
                    .font(.system(size: 17, weight: .bold, design: .rounded))
                    .foregroundStyle(Palette.accentDeep)
            }
            .padding(.horizontal, 12)
            .frame(maxWidth: .infinity, alignment: .leading)
            .frame(height: 56)
            .background(
                UnevenRoundedRectangle(
                    topLeadingRadius: 16,
                    bottomLeadingRadius: 16,
                    bottomTrailingRadius: 4,
                    topTrailingRadius: 4,
                    style: .continuous
                )
                .fill(Color(red: 0.87, green: 0.91, blue: 1.0))
            )

            VStack(alignment: .trailing, spacing: 2) {
                Text("待完成")
                    .font(.system(size: 11, weight: .semibold))
                    .foregroundStyle(WarmPalette.inkSoft)
                Text("\(monthPending) 项")
                    .font(.system(size: 17, weight: .bold, design: .rounded))
                    .foregroundStyle(WarmPalette.ink)
            }
            .padding(.horizontal, 12)
            .frame(maxWidth: .infinity, alignment: .trailing)
            .frame(height: 56)
            .background {
                let shape = UnevenRoundedRectangle(
                    topLeadingRadius: 4,
                    bottomLeadingRadius: 4,
                    bottomTrailingRadius: 16,
                    topTrailingRadius: 16,
                    style: .continuous
                )
                ZStack {
                    shape.fill(Color.white.opacity(0.5))
                    DiagonalStripes(color: WarmPalette.inkSoft.opacity(0.22))
                        .clipShape(shape)
                }
            }
        }
    }

    private var metricCards: some View {
        HStack(spacing: 10) {
            metricCard(
                title: "今天",
                icon: "calendar",
                value: "\(todayPending)",
                unit: "项",
                caption: "共 \(todayItems.count) 项 · 已完成 \(todayItems.count - todayPending)",
                style: .navy
            )
            metricCard(
                title: "接下来",
                icon: "clock",
                value: "\(upcomingItems.count)",
                unit: "项",
                caption: upcomingText,
                style: .lilac
            )
        }
    }

    private enum MetricStyle {
        case navy, lilac
    }

    private func metricCard(title: String, icon: String, value: String, unit: String, caption: String, style: MetricStyle) -> some View {
        let isNavy = style == .navy
        let primary = isNavy ? Color.white : WarmPalette.ink
        let secondary = isNavy ? Color.white.opacity(0.72) : WarmPalette.inkSoft
        return VStack(alignment: .leading, spacing: 0) {
            HStack(spacing: 6) {
                Image(systemName: icon)
                    .font(.system(size: 12, weight: .semibold))
                    .foregroundStyle(isNavy ? Color.white : Palette.accentDeep)
                    .frame(width: 24, height: 24)
                    .background(Circle().fill(isNavy ? Color.white.opacity(0.22) : Color.white.opacity(0.85)))
                Text(title)
                    .font(.system(size: 14, weight: .semibold))
                    .foregroundStyle(primary)
                Spacer(minLength: 0)
            }
            Spacer(minLength: 12)
            HStack(alignment: .firstTextBaseline, spacing: 3) {
                Text(value)
                    .font(.system(size: 26, weight: .bold, design: .rounded))
                    .foregroundStyle(primary)
                Text(unit)
                    .font(.system(size: 13, weight: .semibold))
                    .foregroundStyle(primary)
            }
            Text(caption)
                .font(.system(size: 11, weight: .medium))
                .foregroundStyle(secondary)
                .lineLimit(1)
                .minimumScaleFactor(0.8)
        }
        .padding(14)
        .frame(maxWidth: .infinity, alignment: .leading)
        .frame(height: 118)
        .background {
            let shape = RoundedRectangle(cornerRadius: 22, style: .continuous)
            shape
                .fill(LinearGradient(
                    colors: isNavy
                        ? [WarmPalette.navyTop, WarmPalette.navyBottom]
                        : [WarmPalette.lilacTop, WarmPalette.lilacBottom],
                    startPoint: .topLeading,
                    endPoint: .bottomTrailing
                ))
                .overlay(shape.strokeBorder(Color.white.opacity(isNavy ? 0.18 : 0.7), lineWidth: 1))
        }
        .shadow(color: .black.opacity(0.08), radius: 10, y: 4)
    }

    private var groupsList: some View {
        VStack(alignment: .leading, spacing: 14) {
            ForEach(grouped, id: \.day) { group in
                VStack(alignment: .leading, spacing: 8) {
                    HStack(alignment: .firstTextBaseline) {
                        Button {
                            goToDay(group.day)
                        } label: {
                            VStack(alignment: .leading, spacing: 2) {
                                Text(DayCalc.dayTitle(group.day))
                                    .font(.system(size: 16, weight: .bold))
                                    .foregroundStyle(WarmPalette.ink)
                                if let detail = ChineseCalendar.info(on: group.day).detailText {
                                    Text(detail)
                                        .font(.system(size: 11.5, weight: .medium))
                                        .foregroundStyle(WarmPalette.inkSoft)
                                }
                            }
                        }
                        .buttonStyle(.plain)
                        Spacer()
                        Text("\(group.items.count) 项")
                            .font(.system(size: 12, weight: .medium))
                            .foregroundStyle(WarmPalette.inkSoft)
                    }

                    ForEach(group.items) { item in
                        TodoCard(
                            item: item,
                            onToggle: {
                                withAnimation(.snappy(duration: 0.2)) { store.toggleDone(item) }
                            },
                            onTap: { openEditor(.edit(item)) },
                            onDelete: {
                                withAnimation(.snappy(duration: 0.2)) { store.delete(item) }
                            }
                        )
                    }
                }
            }
        }
        .padding(.top, 6)
    }

    private var emptyState: some View {
        Button {
            openEditor(.new(defaultDate: DayCalc.defaultDate(for: today)))
        } label: {
            HStack(spacing: 8) {
                Image(systemName: "plus.circle.fill")
                    .font(.system(size: 20))
                Text("添加待办")
                    .font(.system(size: 15, weight: .semibold))
                Spacer()
            }
            .foregroundStyle(WarmPalette.inkSoft)
            .padding(.horizontal, 16)
            .padding(.vertical, 16)
            .background {
                RoundedRectangle(cornerRadius: 20, style: .continuous)
                    .fill(Color.white.opacity(0.6))
                    .overlay(RoundedRectangle(cornerRadius: 20, style: .continuous).strokeBorder(Color.white.opacity(0.85), lineWidth: 1))
            }
        }
        .buttonStyle(.plain)
    }
}

private struct DottedLine: Shape {
    func path(in rect: CGRect) -> Path {
        var path = Path()
        path.move(to: CGPoint(x: 0, y: rect.midY))
        path.addLine(to: CGPoint(x: rect.width, y: rect.midY))
        return path
    }
}

private struct DiagonalStripes: View {
    var color: Color
    var spacing: CGFloat = 7

    var body: some View {
        Canvas { context, size in
            var x = -size.height
            while x < size.width + size.height {
                var path = Path()
                path.move(to: CGPoint(x: x, y: size.height))
                path.addLine(to: CGPoint(x: x + size.height, y: 0))
                context.stroke(path, with: .color(color), lineWidth: 1)
                x += spacing
            }
        }
    }
}
