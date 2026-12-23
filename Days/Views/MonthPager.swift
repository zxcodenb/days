import SwiftUI

/// 拖动进度由手势写入；只让读取 dragX 的 MonthPager 重算，避免整页重算。
@Observable
final class MonthDragModel {
    var dragX: CGFloat = 0
}

/// 三个月份网格并排，拖动时左右月份跟随进入，切换时连续滑动。
struct MonthPager: View {
    let month: Date
    let selectedDay: Date
    let marks: [Date: [Date: [TodoCategory]]]
    let dragModel: MonthDragModel
    let pageWidth: CGFloat
    let onSelect: (Date) -> Void

    @AppStorage("days.showLunarOnGrid") private var showLunarOnGrid = true

    private let spacing: CGFloat = 14

    var body: some View {
        let cal = DayCalc.calendar
        let prev = cal.date(byAdding: .month, value: -1, to: month) ?? month
        let next = cal.date(byAdding: .month, value: 1, to: month) ?? month
        let step = pageWidth + spacing
        let pages: [(rel: Int, month: Date)] = [(-1, prev), (0, month), (1, next)]

        ZStack(alignment: .top) {
            ForEach(pages, id: \.month) { page in
                MonthPageView(
                    month: page.month,
                    selectedDay: selectedDay,
                    marks: marks[page.month] ?? [:],
                    showLunar: showLunarOnGrid,
                    onSelect: onSelect
                )
                .equatable()
                .frame(width: pageWidth)
                .offset(x: CGFloat(page.rel) * step + dragModel.dragX)
            }
        }
        .frame(width: pageWidth, alignment: .top)
    }
}

/// Equatable 包装：拖动时 month/selectedDay/marks 未变则跳过页面重建，只更新 offset。
private struct MonthPageView: View, Equatable {
    let month: Date
    let selectedDay: Date
    let marks: [Date: [TodoCategory]]
    let showLunar: Bool
    let onSelect: (Date) -> Void

    static func == (lhs: MonthPageView, rhs: MonthPageView) -> Bool {
        lhs.month == rhs.month
            && lhs.selectedDay == rhs.selectedDay
            && lhs.marks == rhs.marks
            && lhs.showLunar == rhs.showLunar
    }

    var body: some View {
        MonthGridCard(
            month: month,
            selectedDay: selectedDay,
            marks: marks,
            showLunar: showLunar,
            onSelect: onSelect
        )
        .drawingGroup()
    }
}
