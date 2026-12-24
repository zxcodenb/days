import AppIntents
import Foundation
import WidgetKit

struct ShiftWidgetMonthIntent: AppIntent {
    static var title: LocalizedStringResource = "切换台历月份"
    static var description = IntentDescription("在桌面小组件上切换至上一个月或下一个月")
    static var isDiscoverable: Bool { false }

    @Parameter(title: "月份偏移")
    var delta: Int

    init() {
        self.delta = 0
    }

    init(delta: Int) {
        self.delta = delta
    }

    func perform() async throws -> some IntentResult {
        WidgetSync.shiftMonthOffset(by: delta)
        WidgetCenter.shared.reloadTimelines(ofKind: "DaysCalendarWidget")
        return .result()
    }
}

struct ResetWidgetMonthIntent: AppIntent {
    static var title: LocalizedStringResource = "回到本月"
    static var description = IntentDescription("将桌面台历小组件重置回当前月份")
    static var isDiscoverable: Bool { false }

    init() {}

    func perform() async throws -> some IntentResult {
        WidgetSync.resetMonthOffset()
        WidgetCenter.shared.reloadTimelines(ofKind: "DaysCalendarWidget")
        return .result()
    }
}
