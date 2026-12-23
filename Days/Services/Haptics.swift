import UIKit

enum Haptics {
    private static let selectionGen = UISelectionFeedbackGenerator()
    private static let softGen = UIImpactFeedbackGenerator(style: .soft)
    private static let lightGen = UIImpactFeedbackGenerator(style: .light)

    /// 提前唤醒 Taptic Engine，避免首次触发延迟。
    static func prepare() {
        selectionGen.prepare()
        softGen.prepare()
        lightGen.prepare()
    }

    /// 轻微选择器震动，用于拖动过程。
    static func selection() {
        selectionGen.selectionChanged()
        selectionGen.prepare()
    }

    /// 柔和撞击。
    static func soft() {
        softGen.impactOccurred()
        softGen.prepare()
    }

    /// 轻撞击，用于卡片切换确认。
    static func light() {
        lightGen.impactOccurred()
        lightGen.prepare()
    }
}
