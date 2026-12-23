import SwiftUI

struct CalendarHomeView: View {
    @Environment(TodoStore.self) private var store
    @Binding var selectedDay: Date
    @Binding var displayedMonth: Date
    let openEditor: (EditorRoute) -> Void

    @State private var showMonthPicker = false
    @State private var dragModel = MonthDragModel()
    @State private var horizontalDrag = false
    @State private var lastHapticStep = 0

    private var monthItems: [TodoItem] { store.items(inMonthOf: displayedMonth) }
    private var pending: Int { monthItems.filter { !$0.isDone }.count }
    private var done: Int { monthItems.filter(\.isDone).count }
    private var dayItems: [TodoItem] { store.items(on: selectedDay) }
    private var selectedInfo: DayCalendarInfo { ChineseCalendar.info(on: selectedDay) }

    var body: some View {
        GeometryReader { geo in
            let pageWidth = max(geo.size.width - 40, 100)
            let cal = DayCalc.calendar
            let prevMonth = cal.date(byAdding: .month, value: -1, to: displayedMonth) ?? displayedMonth
            let nextMonth = cal.date(byAdding: .month, value: 1, to: displayedMonth) ?? displayedMonth
            let marksByMonth: [Date: [Date: [TodoCategory]]] = [
                prevMonth: store.markedDays(inMonthOf: prevMonth),
                displayedMonth: store.markedDays(inMonthOf: displayedMonth),
                nextMonth: store.markedDays(inMonthOf: nextMonth)
            ]
            ScrollView {
                VStack(alignment: .leading, spacing: 16) {
                    header
                    stats
                    MonthPager(
                        month: displayedMonth,
                        selectedDay: selectedDay,
                        marks: marksByMonth,
                        dragModel: dragModel,
                        pageWidth: pageWidth,
                        onSelect: { day in
                            withAnimation(.snappy(duration: 0.22)) { selectedDay = day }
                        }
                    )
                    daySection
                }
                .padding(.horizontal, 20)
                .padding(.top, 6)
                .padding(.bottom, 120)
            }
            .scrollIndicators(.hidden)
            .simultaneousGesture(monthDragGesture)
        }
        .sheet(isPresented: $showMonthPicker) {
            MonthPickerSheet(displayedMonth: $displayedMonth, selectedDay: $selectedDay)
                .presentationDetents([.height(400)])
                .presentationCornerRadius(34)
                .presentationDragIndicator(.visible)
        }
    }

    private var monthDragGesture: some Gesture {
        DragGesture(minimumDistance: 16)
            .onChanged { value in
                let dx = value.translation.width
                let dy = value.translation.height
                guard abs(dx) > abs(dy) else { return }
                if !horizontalDrag {
                    horizontalDrag = true
                    Haptics.prepare()
                }
                dragModel.dragX = dx
                let step = Int(abs(dx) / 45)
                if step != lastHapticStep {
                    if step > lastHapticStep {
                        Haptics.selection()
                    }
                    lastHapticStep = step
                }
            }
            .onEnded { value in
                guard horizontalDrag else { return }
                horizontalDrag = false
                lastHapticStep = 0
                let dx = value.translation.width
                let predicted = value.predictedEndTranslation.width
                if dx < -50 || predicted < -130 {
                    shiftMonth(by: 1)
                } else if dx > 50 || predicted > 130 {
                    shiftMonth(by: -1)
                } else {
                    withAnimation(.spring(response: 0.34, dampingFraction: 0.84)) {
                        dragModel.dragX = 0
                    }
                }
            }
    }

    private func shiftMonth(by delta: Int) {
        let cal = DayCalc.calendar
        guard let newMonth = cal.date(byAdding: .month, value: delta, to: displayedMonth) else { return }
        Haptics.light()
        withAnimation(.spring(response: 0.42, dampingFraction: 0.85)) {
            dragModel.dragX = 0
            displayedMonth = DayCalc.startOfMonth(newMonth)
            let now = Date()
            if cal.isDate(now, equalTo: newMonth, toGranularity: .month) {
                selectedDay = DayCalc.startOfDay(now)
            } else {
                selectedDay = DayCalc.startOfMonth(newMonth)
            }
        }
    }

    private var header: some View {
        HStack {
            Button {
                showMonthPicker = true
            } label: {
                Text(DayCalc.monthTitle(displayedMonth))
                    .font(.system(size: 34, weight: .bold, design: .rounded))
                    .foregroundStyle(.white)
                    .contentShape(Rectangle())
            }
            .buttonStyle(.plain)

            Spacer()

            Button {
                showMonthPicker = true
            } label: {
                Text("年")
                    .font(.system(size: 16, weight: .semibold))
                    .foregroundStyle(.white)
                    .frame(width: 62, height: 38)
                    .contentShape(Capsule())
            }
            .buttonStyle(.plain)
            .glassCapsule()
        }
        .padding(.top, 4)
    }

    private var stats: some View {
        VStack(alignment: .leading, spacing: 2) {
            Text("\(monthItems.count) 项")
                .font(.system(size: 15, weight: .medium))
                .foregroundStyle(.white.opacity(0.72))
            HStack(alignment: .lastTextBaseline, spacing: 6) {
                Text("\(pending)")
                    .font(.system(size: 56, weight: .bold, design: .rounded))
                    .foregroundStyle(.white)
                    .contentTransition(.numericText())
                Text("待完成")
                    .font(.system(size: 15, weight: .medium))
                    .foregroundStyle(.white.opacity(0.72))
                Spacer()
                Text("已完成 \(done)")
                    .font(.system(size: 14, weight: .medium))
                    .foregroundStyle(.white.opacity(0.72))
            }
        }
        .padding(.bottom, 4)
    }

    private var daySection: some View {
        VStack(alignment: .leading, spacing: 10) {
            VStack(alignment: .leading, spacing: 3) {
                HStack(alignment: .firstTextBaseline) {
                    Text(DayCalc.dayTitle(selectedDay))
                        .font(.system(size: 18, weight: .bold))
                        .foregroundStyle(Palette.pageInk)
                    Spacer()
                    Text("\(dayItems.count) 项")
                        .font(.system(size: 13, weight: .medium))
                        .foregroundStyle(Palette.inkSoft)
                }
                if let detail = selectedInfo.detailText {
                    Text(detail)
                        .font(.system(size: 13, weight: .medium))
                        .foregroundStyle(Palette.inkSoft)
                }
            }
            .padding(.top, 6)

            if dayItems.isEmpty {
                Button {
                    openEditor(.new(defaultDate: DayCalc.defaultDate(for: selectedDay)))
                } label: {
                    HStack(spacing: 8) {
                        Image(systemName: "plus.circle.fill")
                            .font(.system(size: 20))
                        Text("添加待办")
                            .font(.system(size: 15, weight: .semibold))
                        Spacer()
                    }
                    .foregroundStyle(Palette.inkSoft)
                    .padding(.horizontal, 16)
                    .padding(.vertical, 16)
                    .background {
                        let shape = RoundedRectangle(cornerRadius: 20, style: .continuous)
                        shape
                            .fill(Color.white.opacity(0.55))
                            .overlay(shape.strokeBorder(Color.white.opacity(0.8), style: StrokeStyle(lineWidth: 1, dash: [5, 4])))
                    }
                }
                .buttonStyle(.plain)
            } else {
                ForEach(dayItems) { item in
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
}
