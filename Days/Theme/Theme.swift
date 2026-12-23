import SwiftUI

enum Palette {
    static let accent = Color(red: 0.29, green: 0.47, blue: 1.00)
    static let accentDeep = Color(red: 0.20, green: 0.32, blue: 0.92)
    static let ink = Color(white: 0.14)
    static let inkSoft = Color(white: 0.44)
    static let pageInk = Color(red: 0.10, green: 0.12, blue: 0.16)
    static let offBadge = Color(red: 0.16, green: 0.68, blue: 0.44)
    static let workBadge = Color(red: 0.96, green: 0.56, blue: 0.16)
    static let offInk = Color(red: 0.10, green: 0.56, blue: 0.35)
    static let workInk = Color(red: 0.86, green: 0.46, blue: 0.08)
}

/// 顶部深灰、向下渐浅到近白的整页背景。
struct PageBackground: View {
    var body: some View {
        LinearGradient(
            stops: [
                .init(color: Color(red: 0.17, green: 0.18, blue: 0.21), location: 0.00),
                .init(color: Color(red: 0.30, green: 0.31, blue: 0.35), location: 0.20),
                .init(color: Color(red: 0.56, green: 0.58, blue: 0.63), location: 0.42),
                .init(color: Color(red: 0.82, green: 0.84, blue: 0.88), location: 0.62),
                .init(color: Color(red: 0.93, green: 0.95, blue: 0.99), location: 0.80),
                .init(color: Color(white: 0.99), location: 1.00)
            ],
            startPoint: .top,
            endPoint: .bottom
        )
        .ignoresSafeArea()
    }
}

enum WarmPalette {
    static let backgroundTop = Color(red: 0.36, green: 0.20, blue: 0.14)
    static let backgroundMid = Color(red: 0.72, green: 0.38, blue: 0.24)
    static let backgroundLow = Color(red: 0.93, green: 0.70, blue: 0.57)
    static let backgroundBottom = Color(red: 0.97, green: 0.84, blue: 0.75)
    static let panelTop = Color(red: 0.99, green: 0.93, blue: 0.88)
    static let panelBottom = Color(red: 0.97, green: 0.92, blue: 0.88)
    static let cardTop = Color(red: 0.99, green: 0.97, blue: 0.95)
    static let cardBottom = Color(red: 0.96, green: 0.90, blue: 0.85)
    static let backBlue = Color(red: 0.78, green: 0.87, blue: 0.96)
    static let backGreen = Color(red: 0.80, green: 0.90, blue: 0.82)
    static let backYellow = Color(red: 0.95, green: 0.90, blue: 0.74)
    static let backLilac = Color(red: 0.88, green: 0.84, blue: 0.97)
    static let ink = Color(red: 0.20, green: 0.13, blue: 0.10)
    static let inkSoft = Color(red: 0.48, green: 0.38, blue: 0.33)
    static let navyTop = Color(red: 0.30, green: 0.38, blue: 0.72)
    static let navyBottom = Color(red: 0.22, green: 0.28, blue: 0.58)
    static let lilacTop = Color(red: 0.92, green: 0.90, blue: 0.99)
    static let lilacBottom = Color(red: 0.88, green: 0.94, blue: 0.99)
    static let red = Color(red: 0.90, green: 0.25, blue: 0.20)
}

/// 待办页的暖色渐变背景。
struct WarmPageBackground: View {
    var body: some View {
        LinearGradient(
            stops: [
                .init(color: WarmPalette.backgroundTop, location: 0.00),
                .init(color: WarmPalette.backgroundMid, location: 0.35),
                .init(color: WarmPalette.backgroundLow, location: 0.62),
                .init(color: WarmPalette.backgroundBottom, location: 1.00)
            ],
            startPoint: .top,
            endPoint: .bottom
        )
        .ignoresSafeArea()
    }
}

/// 清单 / 设置等浅色页面背景。
struct LightPageBackground: View {
    var body: some View {
        LinearGradient(
            colors: [
                Color(red: 0.86, green: 0.88, blue: 0.93),
                Color(red: 0.95, green: 0.96, blue: 0.99),
                Color.white
            ],
            startPoint: .top,
            endPoint: .bottom
        )
        .ignoresSafeArea()
    }
}

struct GlassCard: ViewModifier {
    var cornerRadius: CGFloat = 28
    /// false 时用静态半透明渐变代替实时模糊材质，动画/拖动时开销更低。
    var material: Bool = true

    func body(content: Content) -> some View {
        content
            .background {
                let shape = RoundedRectangle(cornerRadius: cornerRadius, style: .continuous)
                Group {
                    if material {
                        shape.fill(.ultraThinMaterial)
                    } else {
                        shape.fill(LinearGradient(
                            colors: [
                                Color(white: 0.72).opacity(0.80),
                                Color(white: 0.90).opacity(0.68)
                            ],
                            startPoint: .top,
                            endPoint: .bottom
                        ))
                    }
                }
                .overlay(shape.fill(LinearGradient(
                    colors: [.white.opacity(0.36), .white.opacity(0.08)],
                    startPoint: .top,
                    endPoint: .bottom
                )))
                .overlay(shape.strokeBorder(LinearGradient(
                    colors: [.white.opacity(0.85), .white.opacity(0.28)],
                    startPoint: .topLeading,
                    endPoint: .bottomTrailing
                ), lineWidth: 1.2))
            }
            .shadow(color: .black.opacity(0.18), radius: material ? 26 : 14, y: material ? 14 : 9)
    }
}

struct GlassCapsule: ViewModifier {
    func body(content: Content) -> some View {
        content
            .background {
                let shape = Capsule(style: .continuous)
                shape
                    .fill(.ultraThinMaterial)
                    .overlay(shape.fill(LinearGradient(
                        colors: [.white.opacity(0.30), .white.opacity(0.06)],
                        startPoint: .top,
                        endPoint: .bottom
                    )))
                    .overlay(shape.strokeBorder(LinearGradient(
                        colors: [.white.opacity(0.75), .white.opacity(0.25)],
                        startPoint: .topLeading,
                        endPoint: .bottomTrailing
                    ), lineWidth: 1))
            }
            .shadow(color: .black.opacity(0.16), radius: 14, y: 6)
    }
}

extension View {
    func glassCard(cornerRadius: CGFloat = 28, material: Bool = true) -> some View {
        modifier(GlassCard(cornerRadius: cornerRadius, material: material))
    }

    func glassCapsule() -> some View {
        modifier(GlassCapsule())
    }
}
