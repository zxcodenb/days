package main

import (
	"fmt"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
)

func (s *appState) newCategory() string {
	if s.DefaultCategory == "" {
		return "life"
	}
	return s.DefaultCategory
}

func settingsScreen(cx *core.Scope, state *core.Signal[*appState], call func(map[string]any, func(*appState, string))) core.Node {
	expanded := core.NewSignal(cx, "")
	set := func(key string, value any) {
		cx.PlayHaptic(core.HapticSelection)
		call(map[string]any{"type": "preference", "key": key, "value": value}, nil)
		expanded.Set("")
	}
	action := func(name string) func() {
		return func() { call(map[string]any{"type": name}, nil) }
	}
	return core.Scroll{
		HideIndicator: true,
		Style:         core.Style{FlexGrow: 1},
		Children: []core.Node{core.Dynamic(func(*core.Scope) core.Node {
			s := state.Get()
			open := expanded.Get()
			panel := func(title, value string, content func() core.Node) core.Node {
				row := settingsLink(title, value, open == title, func() {
					if open == title {
						expanded.Set("")
					} else {
						expanded.Set(title)
					}
				})
				if open != title {
					return row
				}
				return core.View{Style: core.Style{Direction: core.Column, Padding: core.Edges{Bottom: 12}}, Children: []core.Node{row, content()}}
			}
			choice := func(title, key, value string, options []settingOption) core.Node {
				return panel(title, choiceTitle(options, value), func() core.Node {
					return choiceButtons(options, value, func(v string) { set(key, v) })
				})
			}
			timeTitle := "自动"
			if s.DefaultTime >= 0 {
				timeTitle = fmt.Sprintf("%02d:%02d", s.DefaultTime/60, s.DefaultTime%60)
			}
			permission := settingsLink("通知权限", s.NotificationState, false, action("notification-settings"))
			if s.CanRequestNotifications {
				permission = core.View{Style: core.Style{Direction: core.Column}, Children: []core.Node{
					settingsLink("通知权限", "尚未询问 · 申请权限", false, action("request-notifications")),
					settingsLink("系统通知设置", "", false, action("notification-settings")),
				}}
			}
			return core.View{
				Style: core.Style{Direction: core.Column, Gap: 20, Padding: core.Edges{Top: 12, Left: 20, Right: 20, Bottom: 126}},
				Children: []core.Node{
					core.Text{Content: "设置", Style: core.Style{FontSize: 28, FontWeight: core.FontWeightBold, Color: ink, LetterSpacing: -0.5}},
					settingsGroup("日历显示", svgCalendarTab, accent,
						settingsToggle("显示农历与节气", "show-lunar-switch", s.ShowLunar, func(v bool) {
							cx.PlayHaptic(core.HapticSelection)
							call(map[string]any{"type": "show-lunar", "value": v}, nil)
						}),
						settingsToggle("显示节日", "show-festival-switch", s.ShowFestival, func(v bool) {
							cx.PlayHaptic(core.HapticSelection)
							call(map[string]any{"type": "show-festival", "value": v}, nil)
						}),
						panel("每周开始于", choiceTitle(weekOptions, s.SundayFirst), func() core.Node {
							return choiceButtons(weekOptions, s.SundayFirst, func(v bool) { set("sundayFirst", v) })
						}),
						choice("周末样式", "weekend", s.Weekend, weekendOptions),
						settingsToggle("显示相邻月份日期", "adjacent-switch", !s.HideAdjacent, func(v bool) { set("hideAdjacent", !v) }),
					),
					settingsGroup("提醒", svgBell, core.RGB(0xdb7519),
						permission,
						settingsToggle("新待办默认开启提醒", "default-reminder-switch", s.DefaultReminder, func(v bool) { set("defaultReminder", v) }),
						settingsLink("新待办默认时间", timeTitle, false, action("pick-time")),
						panel("默认提醒时间", choiceTitle(leadOptions, s.DefaultLead), func() core.Node {
							return choiceButtons(leadOptions, s.DefaultLead, func(v int) { set("defaultLead", v) })
						}),
					),
					settingsGroup("待办偏好", svgListTab, core.RGB(0x168858),
						panel("默认分类", categoryTitle(s.newCategory()), func() core.Node {
							return core.View{Style: core.Style{Direction: core.Row, Wrap: core.Wrap, Gap: 8}, Children: categoryButtons(cx, s.newCategory(), func(v string) { set("defaultCategory", v) })}
						}),
						choice("默认日期", "defaultDate", s.DefaultDate, dateOptions),
						settingsToggle("隐藏已完成待办", "hide-completed-switch", s.HideCompleted, func(v bool) { set("hideCompleted", v) }),
						settingsToggle("删除前确认", "confirm-delete-switch", s.ConfirmDelete, func(v bool) { set("confirmDelete", v) }),
					),
					settingsGroup("关于", svgSparkle, core.RGB(0x7451d4),
						settingsRow("Days", label(fmt.Sprintf("版本 %s (%s)", s.AppVersion, s.AppBuild), 14, false, muted)),
						panel("隐私说明", "", func() core.Node {
							return core.Text{Content: "待办和偏好保存在本机。桌面小组件通过系统钥匙串读取日历摘要和今日待办。提醒由 iOS 在本机发送，通知预览可能显示标题和备注。反馈会打开 GitHub，不会自动附带待办内容。", Style: core.Style{FontSize: 13, Color: muted}}
						}),
						settingsLink("意见反馈", "GitHub", false, action("feedback")),
					),
				},
			}
		})},
	}
}

func settingsGroup(title string, icon *core.SVG, tint core.Color, rows ...core.Node) core.Node {
	children := make([]core.Node, 0, len(rows)*2-1)
	for i, row := range rows {
		if i > 0 {
			children = append(children, core.View{Style: core.Style{Height: core.Pt(0.6), Background: divider}})
		}
		children = append(children, row)
	}
	return core.View{Style: core.Style{Direction: core.Column, Gap: 8}, Children: []core.Node{
		core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 7, Padding: core.Edges{Left: 4}}, Children: []core.Node{
			iconNode(icon, 17, tint), label(title, 14, true, ink),
		}},
		core.View{Style: core.Style{
			Direction: core.Column, Padding: core.Symmetric(2, 16), Background: paper, CornerRadius: 18, BorderColor: divider, BorderWidth: 0.6,
			Shadows: []core.BoxShadow{{Offset: core.Point{Y: 3}, Blur: 12, Color: core.RGBA(0x0f172a, 0.035)}},
		}, Children: children},
	}}
}

func settingsRow(title string, controls ...core.Node) core.View {
	return core.View{Style: core.Style{Width: core.Pct(100), Direction: core.Row, MinHeight: core.Pt(49), AlignItems: core.AlignCenter, Gap: 8}, Children: append([]core.Node{
		core.Text{Content: title, Style: core.Style{FlexGrow: 1, FontSize: 15, FontWeight: core.FontWeightMedium, Color: ink}},
	}, controls...)}
}

func settingsToggle(title, id string, checked bool, change func(bool)) core.Node {
	return settingsRow(title, toggleSwitch(title, id, func() bool { return checked }, change))
}

func settingsLink(title, value string, expanded bool, action func()) core.Node {
	icon := svgChevronRight
	if expanded {
		icon = svgChevronDown
	}
	row := settingsRow(title, label(value, 14, false, muted), iconNode(icon, 13, mutedLight))
	return base.Button{Label: title, OnPress: func(core.PressEvent) { action() }, Style: row.Style, Children: row.Children}
}

type option[T comparable] struct {
	value T
	title string
}

type settingOption = option[string]

var weekOptions = []option[bool]{{false, "周一"}, {true, "周日"}}
var weekendOptions = []settingOption{{"muted", "浅灰"}, {"normal", "与工作日相同"}, {"blue", "蓝色"}}
var dateOptions = []settingOption{{"context", "跟随当前页面"}, {"selected", "日历选中日"}, {"today", "今天"}, {"tomorrow", "明天"}}
var leadOptions = []option[int]{{0, "准时"}, {5, "提前 5 分钟"}, {15, "提前 15 分钟"}, {30, "提前 30 分钟"}, {60, "提前 1 小时"}, {1440, "提前 1 天"}}

func choiceTitle[T comparable](options []option[T], value T) string {
	for _, item := range options {
		if item.value == value {
			return item.title
		}
	}
	return options[0].title
}

func choiceButtons[T comparable](options []option[T], value T, change func(T)) core.Node {
	buttons := make([]core.Node, 0, len(options))
	for _, item := range options {
		bg, fg := pillBg, ink
		if item.value == value {
			bg, fg = ink, paper
		}
		buttons = append(buttons, base.Button{
			Label: item.title, OnPress: func(core.PressEvent) { change(item.value) },
			Style:    core.Style{MinHeight: core.Pt(36), Padding: core.Symmetric(8, 12), CornerRadius: 12, Background: bg, JustifyContent: core.JustifyCenter},
			Children: []core.Node{label(item.title, 13, true, fg)},
		})
	}
	return core.View{Style: core.Style{Direction: core.Row, Wrap: core.Wrap, Gap: 8}, Children: buttons}
}
