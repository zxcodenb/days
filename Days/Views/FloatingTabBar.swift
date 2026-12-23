import SwiftUI

struct FloatingTabBar: View {
    @Binding var tab: AppTab
    let onAdd: () -> Void

    var body: some View {
        HStack(spacing: 10) {
            HStack(spacing: 4) {
                ForEach(AppTab.allCases) { item in
                    let selected = tab == item
                    Button {
                        withAnimation(.snappy(duration: 0.2)) { tab = item }
                    } label: {
                        VStack(spacing: 3) {
                            Image(systemName: item.icon)
                                .font(.system(size: 17, weight: .semibold))
                                .symbolVariant(selected ? .fill : .none)
                            Text(item.title)
                                .font(.system(size: 10, weight: .semibold))
                        }
                        .foregroundStyle(selected ? Palette.accentDeep : Color(white: 0.38))
                        .frame(width: 62, height: 48)
                        .background {
                            if selected {
                                RoundedRectangle(cornerRadius: 24, style: .continuous)
                                    .fill(Color.white.opacity(0.85))
                                    .shadow(color: .black.opacity(0.10), radius: 6, y: 2)
                            }
                        }
                        .contentShape(RoundedRectangle(cornerRadius: 24, style: .continuous))
                    }
                    .buttonStyle(.plain)
                }
            }
            .padding(5)
            .glassCapsule()

            Button(action: onAdd) {
                Image(systemName: "plus")
                    .font(.system(size: 20, weight: .bold))
                    .foregroundStyle(.white)
                    .frame(width: 56, height: 56)
                    .background {
                        Circle()
                            .fill(LinearGradient(
                                colors: [Palette.accent, Palette.accentDeep],
                                startPoint: .topLeading,
                                endPoint: .bottomTrailing
                            ))
                            .overlay(Circle().strokeBorder(Color.white.opacity(0.5), lineWidth: 1))
                    }
                    .shadow(color: Palette.accentDeep.opacity(0.35), radius: 12, y: 6)
            }
            .buttonStyle(.plain)
            .accessibilityLabel("新建待办")
        }
        .padding(.horizontal, 20)
        .padding(.bottom, 4)
    }
}
