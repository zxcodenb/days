import SwiftUI

struct ItemEditorView: View {
    @Environment(TodoStore.self) private var store
    @Environment(\.dismiss) private var dismiss

    @State private var draft: TodoItem
    @State private var reminderDenied = false
    let isNew: Bool

    init(item: TodoItem?, defaultDate: Date) {
        if let item {
            _draft = State(initialValue: item)
            isNew = false
        } else {
            _draft = State(initialValue: TodoItem(title: "", date: defaultDate))
            isNew = true
        }
    }

    private var canSave: Bool {
        !draft.title.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty
    }

    var body: some View {
        NavigationStack {
            Form {
                Section {
                    TextField("标题", text: $draft.title)
                        .font(.system(size: 18, weight: .semibold))
                }

                Section {
                    DatePicker("日期与时间", selection: $draft.date, displayedComponents: [.date, .hourAndMinute])
                        .environment(\.locale, Locale(identifier: "zh_CN"))
                }

                Section {
                    categoryPicker
                } header: {
                    Text("分类")
                }

                Section {
                    Toggle("到时提醒", isOn: $draft.hasReminder)
                    if reminderDenied {
                        Text("通知权限未开启，请在系统设置中允许通知")
                            .font(.system(size: 12))
                            .foregroundStyle(.red)
                    }
                }

                Section {
                    TextField("备注", text: $draft.note, axis: .vertical)
                        .lineLimit(2...4)
                } header: {
                    Text("备注")
                }

                if !isNew {
                    Section {
                        Button(role: .destructive) {
                            store.delete(draft)
                            dismiss()
                        } label: {
                            HStack {
                                Spacer()
                                Text("删除待办")
                                Spacer()
                            }
                        }
                    }
                }
            }
            .scrollContentBackground(.hidden)
            .background(editorBackground.ignoresSafeArea())
            .navigationTitle(isNew ? "新建待办" : "编辑待办")
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    Button("取消") { dismiss() }
                }
                ToolbarItem(placement: .confirmationAction) {
                    Button("保存") { save() }
                        .disabled(!canSave)
                }
            }
            .onChange(of: draft.hasReminder) { _, enabled in
                guard enabled else { return }
                reminderDenied = false
                Task { @MainActor in
                    let granted = await NotificationManager.shared.requestAuthorization()
                    if !granted {
                        draft.hasReminder = false
                        reminderDenied = true
                    }
                }
            }
        }
    }

    private var editorBackground: some View {
        LinearGradient(
            colors: [Color(red: 0.94, green: 0.95, blue: 0.98), .white],
            startPoint: .top,
            endPoint: .bottom
        )
    }

    private var categoryPicker: some View {
        ScrollView(.horizontal, showsIndicators: false) {
            HStack(spacing: 8) {
                ForEach(TodoCategory.allCases) { category in
                    let selected = draft.category == category
                    Button {
                        draft.category = category
                    } label: {
                        HStack(spacing: 5) {
                            Text(category.emoji)
                                .font(.system(size: 15))
                            Text(category.title)
                                .font(.system(size: 14, weight: .semibold))
                        }
                        .foregroundStyle(selected ? Color.white : Palette.ink)
                        .padding(.horizontal, 12)
                        .padding(.vertical, 8)
                        .background {
                            Capsule().fill(selected ? AnyShapeStyle(category.tint) : AnyShapeStyle(Color.white.opacity(0.7)))
                        }
                        .overlay {
                            Capsule().strokeBorder(selected ? Color.clear : Color.black.opacity(0.06), lineWidth: 1)
                        }
                    }
                    .buttonStyle(.plain)
                }
            }
            .padding(.vertical, 2)
        }
    }

    private func save() {
        var item = draft
        item.title = item.title.trimmingCharacters(in: .whitespacesAndNewlines)
        if isNew {
            store.add(item)
        } else {
            store.update(item)
        }
        dismiss()
    }
}
