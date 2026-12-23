import SwiftUI

struct SettingsView: View {
    @AppStorage("days.showLunarOnGrid") private var showLunarOnGrid = true

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 16) {
                Text("设置")
                    .font(.system(size: 34, weight: .bold, design: .rounded))
                    .foregroundStyle(Palette.pageInk)
                    .padding(.top, 6)

                HStack(spacing: 12) {
                    Image(systemName: "calendar")
                        .font(.system(size: 17, weight: .semibold))
                        .foregroundStyle(Palette.accent)
                        .frame(width: 38, height: 38)
                        .background {
                            RoundedRectangle(cornerRadius: 12, style: .continuous)
                                .fill(Palette.accent.opacity(0.12))
                        }

                    Text("在格子上显示农历")
                        .font(.system(size: 16, weight: .semibold))
                        .foregroundStyle(Palette.ink)

                    Spacer()

                    Toggle("", isOn: $showLunarOnGrid)
                        .labelsHidden()
                        .tint(Palette.accent)
                }
                .padding(.horizontal, 14)
                .padding(.vertical, 12)
                .background {
                    let shape = RoundedRectangle(cornerRadius: 22, style: .continuous)
                    shape
                        .fill(LinearGradient(
                            colors: [
                                Color.white.opacity(0.92),
                                Color(red: 0.93, green: 0.95, blue: 1.0).opacity(0.78)
                            ],
                            startPoint: .topLeading,
                            endPoint: .bottomTrailing
                        ))
                        .overlay(shape.strokeBorder(Color.white.opacity(0.9), lineWidth: 1))
                }
                .shadow(color: .black.opacity(0.10), radius: 14, y: 6)
            }
            .padding(.horizontal, 20)
            .padding(.top, 6)
            .padding(.bottom, 120)
            .frame(maxWidth: .infinity, alignment: .leading)
        }
        .scrollIndicators(.hidden)
        .background(LightPageBackground())
    }
}
