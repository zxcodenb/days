import SwiftUI

struct TodoCard: View {
    let item: TodoItem
    let onToggle: () -> Void
    let onTap: () -> Void
    let onDelete: () -> Void

    var body: some View {
        HStack(spacing: 12) {
            Text(item.category.emoji)
                .font(.system(size: 22))
                .frame(width: 44, height: 44)
                .background {
                    let shape = RoundedRectangle(cornerRadius: 14, style: .continuous)
                    shape
                        .fill(Color.white.opacity(0.9))
                        .overlay(shape.strokeBorder(Color.white, lineWidth: 1))
                        .shadow(color: .black.opacity(0.08), radius: 6, y: 2)
                }

            VStack(alignment: .leading, spacing: 5) {
                Text(item.title)
                    .font(.system(size: 16, weight: .semibold))
                    .foregroundStyle(item.isDone ? Palette.inkSoft : Palette.ink)
                    .strikethrough(item.isDone, color: Palette.inkSoft)
                    .lineLimit(2)

                HStack(spacing: 6) {
                    Text(item.timeText)
                        .font(.system(size: 13, weight: .medium, design: .rounded))
                        .foregroundStyle(Palette.inkSoft)
                    Text(item.category.title)
                        .font(.system(size: 11, weight: .semibold))
                        .foregroundStyle(item.category.tint)
                        .padding(.horizontal, 7)
                        .padding(.vertical, 2)
                        .background(Capsule().fill(item.category.tint.opacity(0.15)))
                    if item.hasReminder {
                        Image(systemName: "bell.fill")
                            .font(.system(size: 10, weight: .semibold))
                            .foregroundStyle(item.category.tint)
                    }
                }
            }

            Spacer(minLength: 4)

            Button(action: onToggle) {
                Image(systemName: item.isDone ? "checkmark.circle.fill" : "circle")
                    .font(.system(size: 26, weight: .medium))
                    .foregroundStyle(item.isDone ? Palette.accent : Color(white: 0.62))
                    .contentShape(Circle())
            }
            .buttonStyle(.plain)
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
        .contentShape(RoundedRectangle(cornerRadius: 22, style: .continuous))
        .onTapGesture(perform: onTap)
        .contextMenu {
            Button {
                onToggle()
            } label: {
                Label(item.isDone ? "标记为未完成" : "标记为已完成", systemImage: item.isDone ? "circle" : "checkmark.circle")
            }
            Button(role: .destructive) {
                onDelete()
            } label: {
                Label("删除", systemImage: "trash")
            }
        }
    }
}
