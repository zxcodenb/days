import SwiftUI

struct MonthPickerSheet: View {
    @Environment(\.dismiss) private var dismiss
    @Binding var displayedMonth: Date
    @Binding var selectedDay: Date
    @State private var year: Int

    private let columns = Array(repeating: GridItem(.flexible(), spacing: 10), count: 3)

    init(displayedMonth: Binding<Date>, selectedDay: Binding<Date>) {
        _displayedMonth = displayedMonth
        _selectedDay = selectedDay
        _year = State(initialValue: DayCalc.calendar.component(.year, from: displayedMonth.wrappedValue))
    }

    var body: some View {
        let cal = DayCalc.calendar
        let now = Date()
        let currentYear = cal.component(.year, from: now)
        let currentMonth = cal.component(.month, from: now)
        let pickedYear = cal.component(.year, from: displayedMonth)
        let pickedMonth = cal.component(.month, from: displayedMonth)

        VStack(spacing: 18) {
            HStack {
                Button {
                    year -= 1
                } label: {
                    Image(systemName: "chevron.left")
                        .font(.system(size: 16, weight: .semibold))
                        .frame(width: 40, height: 40)
                }
                .buttonStyle(.plain)

                Spacer()

                Text(verbatim: "\(year)年")
                    .font(.system(size: 20, weight: .bold, design: .rounded))

                Spacer()

                Button {
                    year += 1
                } label: {
                    Image(systemName: "chevron.right")
                        .font(.system(size: 16, weight: .semibold))
                        .frame(width: 40, height: 40)
                }
                .buttonStyle(.plain)
            }
            .foregroundStyle(Palette.ink)
            .padding(.top, 14)

            LazyVGrid(columns: columns, spacing: 10) {
                ForEach(1...12, id: \.self) { month in
                    let isPicked = month == pickedMonth && year == pickedYear
                    let isCurrent = month == currentMonth && year == currentYear
                    Button {
                        pick(month: month)
                    } label: {
                        Text("\(month)月")
                            .font(.system(size: 16, weight: .semibold))
                            .foregroundStyle(isPicked ? Color.white : Palette.ink)
                            .frame(maxWidth: .infinity)
                            .frame(height: 46)
                            .background {
                                RoundedRectangle(cornerRadius: 14, style: .continuous)
                                    .fill(isPicked
                                          ? AnyShapeStyle(Palette.accent)
                                          : AnyShapeStyle(Color(red: 0.93, green: 0.94, blue: 0.97)))
                            }
                            .overlay {
                                if isCurrent && !isPicked {
                                    RoundedRectangle(cornerRadius: 14, style: .continuous)
                                        .strokeBorder(Palette.accent.opacity(0.6), lineWidth: 1.5)
                                }
                            }
                    }
                    .buttonStyle(.plain)
                }
            }

            Button {
                let today = Date()
                displayedMonth = DayCalc.startOfMonth(today)
                selectedDay = DayCalc.startOfDay(today)
                dismiss()
            } label: {
                Text("回到今天")
                    .font(.system(size: 15, weight: .semibold))
                    .foregroundStyle(Palette.accent)
                    .frame(maxWidth: .infinity)
                    .frame(height: 44)
                    .background(Capsule().fill(Palette.accent.opacity(0.12)))
            }
            .buttonStyle(.plain)
        }
        .padding(.horizontal, 20)
        .padding(.bottom, 16)
        .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .top)
        .background(Color(red: 0.97, green: 0.98, blue: 1.0).ignoresSafeArea())
    }

    private func pick(month: Int) {
        let cal = DayCalc.calendar
        var comps = DateComponents()
        comps.year = year
        comps.month = month
        comps.day = 1
        guard let first = cal.date(from: comps) else { return }
        withAnimation(.snappy(duration: 0.25)) {
            displayedMonth = first
            let now = Date()
            if cal.isDate(first, equalTo: now, toGranularity: .month) {
                selectedDay = DayCalc.startOfDay(now)
            } else {
                selectedDay = first
            }
        }
        dismiss()
    }
}
