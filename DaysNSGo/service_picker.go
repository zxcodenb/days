package main

import (
	"strings"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
)

func serviceField(id string, open func()) core.Node {
	name := "选择订阅服务"
	var icon core.Node = iconNode(svgPlus, 22, muted)
	if p := serviceCatalog[id]; p != nil {
		name = p.name
		icon = p.tile.tile(32, 0, core.Alpha(1))
	} else if id != "" {
		name = "自定义"
		icon = iconNode(svgSparkle, 22, muted)
	}
	style := inputStyle()
	style.Direction, style.AlignItems, style.Gap = core.Row, core.AlignCenter, 12
	return base.Button{TestID: "service-field", Label: "选择订阅服务", OnPress: func(core.PressEvent) { open() }, Style: style,
		Children: []core.Node{icon, core.Text{Content: name, Style: core.Style{FlexGrow: 1, FontSize: 15, Color: ink, FontWeight: core.FontWeightSemibold}}, iconNode(svgChevronRight, 14, muted)},
	}
}

// Saved subscriptions double as reusable choices, including custom services.
func savedServices(items []task) []servicePreset {
	var saved []servicePreset
	seen := make(map[string]bool)
	for _, item := range items {
		if item.SubscriptionIcon == "" {
			continue
		}
		id := item.SubscriptionIcon
		p := serviceCatalog[id]
		if p == nil {
			id = customServiceID + ":" + serviceKey(item.Title)
		}
		if seen[id] {
			continue
		}
		seen[id] = true
		if p != nil {
			saved = append(saved, *p)
		} else {
			saved = append(saved, servicePreset{item.Title, serviceKey(item.Title), customService(item.Title)})
		}
	}
	return saved
}

func servicePicker(cx *core.Scope, selected string, items []task, back func(), choose func(string, string)) core.Node {
	query := core.NewSignal(cx, "")
	category := core.NewSignal(cx, "")
	saved := savedServices(items)
	options := []settingOption{{"", "全部"}}
	for _, group := range serviceGroups {
		options = append(options, settingOption{group.name, group.name})
	}
	selectService := func(id, name string) {
		cx.PlayHaptic(core.HapticSelection)
		choose(id, name)
	}
	custom := textButton("自定义", func() { selectService(customServiceID, strings.TrimSpace(query.Get())) }, accent)
	searchStyle := inputStyle()
	searchStyle.FlexGrow, searchStyle.FlexBasis = 1, core.Pt(0)
	return editorPage(core.View{
		Style: core.Style{Width: core.Pct(100), FlexGrow: 1, FlexBasis: core.Pt(0), Gap: 12, Padding: core.Edges{Top: 12, Left: 20, Right: 20}, PaddingEnv: core.EnvEdges{Bottom: core.EnvKeyboard}},
		Children: []core.Node{
			editorHeading("返回", back, label("选择服务", 17, true, ink), custom),
			core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter}, Children: []core.Node{
				core.Input{
					TestID: "service-search", Label: "搜索服务", Placeholder: "搜索服务名称或别名",
					Style: searchStyle, Value: query.Get, OnChange: query.Set,
					NoAutoCorrect: true, AutoCapitalize: core.AutoCapitalizeNone, ReturnKeyType: core.ReturnKeySearch,
				},
				core.Dynamic(func(*core.Scope) core.Node {
					if query.Get() == "" {
						return core.View{}
					}
					return textButton("清空", func() { query.Set("") }, muted)
				}),
			}},
			core.Dynamic(func(*core.Scope) core.Node {
				text := strings.TrimSpace(query.Get())
				key := serviceKey(text)
				filter := category.Get()
				var rows []core.Node
				if key == "" {
					rows = append(rows, choiceButtons(options, filter, category.Set))
				} else {
					filter = ""
				}
				var sections []core.Node
				var used map[string]bool
				if filter == "" && len(saved) > 0 {
					used = make(map[string]bool, len(saved))
					var prior []servicePreset
					for _, p := range saved {
						if !strings.Contains(p.keywords, key) {
							continue
						}
						used[p.tile.id] = true
						prior = append(prior, p)
					}
					if len(prior) > 0 {
						sections = append(sections, serviceSection("已用服务", prior, selected, selectService))
					}
				}
				for _, group := range serviceGroups {
					if filter != "" && filter != group.name {
						continue
					}
					var matches []servicePreset
					for _, p := range group.presets {
						if !used[p.tile.id] && strings.Contains(p.keywords, key) {
							matches = append(matches, p)
						}
					}
					if len(matches) > 0 {
						sections = append(sections, serviceSection(group.name, matches, selected, selectService))
					}
				}
				if key != "" {
					if len(sections) == 0 {
						sections = append(sections, label("没有匹配的服务", 14, false, muted))
					}
					sections = append(sections, base.Button{TestID: "service-create", Label: "使用搜索词新建", OnPress: func(core.PressEvent) { selectService(customServiceID, text) },
						Style:    core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 10, Padding: core.All(14), Background: paper, CornerRadius: 14},
						Children: []core.Node{iconNode(svgPlus, 18, accent), core.Text{Content: "自定义「" + text + "」", MaxLines: 2, Style: core.Style{FlexGrow: 1, FlexBasis: core.Pt(0), FontSize: 15, Color: accent}}},
					})
				}
				rows = append(rows, core.Scroll{
					HideIndicator: true,
					Style:         core.Style{FlexGrow: 1, FlexBasis: core.Pt(0), Width: core.Pct(100)},
					Children:      []core.Node{core.View{Style: core.Style{Width: core.Pct(100), Gap: 18, Padding: core.Edges{Top: 6, Bottom: 28}}, Children: sections}},
				})
				return core.View{Style: core.Style{FlexGrow: 1, FlexBasis: core.Pt(0), Gap: 12}, Children: rows}
			}),
		},
	})
}

func serviceSection(title string, presets []servicePreset, selected string, choose func(string, string)) core.Node {
	buttons := make([]core.Node, 0, len(presets))
	for _, p := range presets {
		style := core.Style{Width: core.Pct(100.0 / 3), MinHeight: core.Pt(84), Gap: 8, AlignItems: core.AlignCenter, Padding: core.Symmetric(10, 3), CornerRadius: 14, Pressed: &core.Style{Transform: core.Transform{Scale: 0.94}}}
		if p.tile.id == selected && selected != customServiceID {
			style.Background = core.RGBA(0x356bf2, 0.1)
		}
		buttons = append(buttons, base.Button{Label: p.name, Style: style, OnPress: func(core.PressEvent) { choose(p.tile.id, p.name) },
			Children: []core.Node{p.tile.tile(40, 0, core.Alpha(1)), core.Text{Content: p.name, MaxLines: 2, Style: core.Style{FontSize: 12, TextAlign: core.TextAlignCenter, FontWeight: core.FontWeightSemibold, Color: ink}}},
		})
	}
	return core.View{Style: core.Style{Gap: 8}, Children: []core.Node{
		fieldLabel(title),
		core.View{Style: core.Style{Direction: core.Row, Wrap: core.Wrap, Background: paper, CornerRadius: 18, Padding: core.All(6)}, Children: buttons},
	}}
}
