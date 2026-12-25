package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
)

var (
	ink        = core.RGB(0x111216)
	muted      = core.RGB(0x7b7e86)
	mutedLight = core.RGB(0x9ea1aa)
	paper      = core.RGB(0xffffff)
	canvas     = core.RGB(0xfafafb)
	pillBg     = core.RGB(0xf1f2f5)
	divider    = core.RGBA(0x000000, 0.06)
	accent     = core.RGB(0x356bf2)
	doneGreen  = core.RGB(0x20b46c)
	dangerRed  = core.RGB(0xd93848)
)

func main() { nsgo.Run(Root) }

func Root(cx *core.Scope) core.Node {
	initial := parseState(cx.HostParams())
	state := core.NewSignal(cx, initial)
	rows := core.NewCollection(cx, func(entry listEntry) string { return entry.ID }, listEntries(initial.Items))
	cx.OnHostEvent("calendar-state", func(data any) {
		updated := parseState(data)
		state.Set(updated)
		rows.Replace(listEntries(updated.Items))
	})

	tab := core.NewSignal(cx, "calendar")
	listScope := core.NewSignal(cx, "month") // "month"（近期日程）或 "day"（选中日待办）
	editor := core.NewSignal(cx, (*editorState)(nil))
	picker := core.NewSignal(cx, false)
	message := core.NewSignal(cx, "")
	deck := newCalendarDeck(cx)

	// 顶部 Hero 大数字滚轮切换动画状态
	initPending, _, _ := initial.monthPendingAndDone(initial.month())
	heroPrev := core.NewSignal(cx, initPending)
	heroDir := core.NewSignal(cx, 1)
	heroRoll := core.NewAnimatedValue(cx, 1)
	var heroAnim *core.AnimationRun

	animateHero := func(oldPending, newPending, dir int) {
		if oldPending == newPending {
			return
		}
		if heroAnim != nil {
			heroAnim.Stop()
		}
		heroPrev.Set(oldPending)
		if dir == 0 {
			dir = 1
		}
		heroDir.Set(dir)
		heroRoll.Set(0)
		heroAnim = cx.StartAnimation(core.Spring(heroRoll, 1, core.SpringConfig{
			Stiffness: 240,
			Damping:   24,
		}), nil)
	}

	draft := newEditor(cx, "", "", "", time.Now(), "life", false, false)

	call := func(data map[string]any, done func(*appState, string)) {
		oldState := state.Get()
		oldPending, _, _ := oldState.monthPendingAndDone(oldState.month())
		cx.CallHost("action", data, func(result any, err error) {
			if err != nil {
				message.Set("保存失败，请重试")
				return
			}
			text, _ := result.(string)
			var response struct {
				State   string `json:"state"`
				Message string `json:"message"`
			}
			if text == "" || jsonUnmarshal(text, &response) != nil {
				return
			}
			if response.State != "" {
				updated := parseState(response.State)
				state.Set(updated)
				rows.Replace(listEntries(updated.Items))
				newPending, _, _ := updated.monthPendingAndDone(updated.month())
				dir := 1
				if updated.Month < oldState.Month {
					dir = -1
				}
				animateHero(oldPending, newPending, dir)
			}
			message.Set(response.Message)
			if done != nil {
				done(state.Get(), response.Message)
			}
		})
	}

	// 注意：所有会触发视图重建的 signal 写入均在 CallHost 回调中完成，
	// 避免提前销毁当前按钮的动态作用域而导致 CallHost 回复被丢弃。
	shiftMonthAnimated := func(delta int, fromProgress float64) {
		oldMonth := state.Get().month()
		call(map[string]any{"type": "shift-month", "delta": delta}, func(*appState, string) {
			listScope.Set("month")
			deck.startFlip(cx, oldMonth, delta, fromProgress)
		})
	}

	selectDay := func(day time.Time) {
		cx.PlayHaptic(core.HapticSelection)
		call(map[string]any{"type": "select-day", "date": float64(day.Unix())}, func(*appState, string) {
			listScope.Set("day")
		})
	}

	jumpToday := func() {
		cx.PlayHaptic(core.HapticLight)
		call(map[string]any{"type": "today"}, func(*appState, string) {
			listScope.Set("month")
		})
	}

	openNew := func(date time.Time) {
		cx.PlayHaptic(core.HapticLight)
		draft.ID = ""
		draft.Title.Set("")
		draft.Note.Set("")
		draft.Date.Set(date)
		draft.Category.Set("life")
		draft.Done.Set(false)
		draft.Reminder.Set(false)
		editor.Set(draft)
		message.Set("")
	}
	openEdit := func(item task) {
		draft.ID = item.ID
		draft.Title.Set(item.Title)
		draft.Note.Set(item.Note)
		draft.Date.Set(time.Unix(int64(item.Date), 0).In(time.Local))
		draft.Category.Set(item.Category)
		draft.Done.Set(item.Done)
		draft.Reminder.Set(item.Reminder)
		editor.Set(draft)
		message.Set("")
	}
	cancelEdit := func() {
		editor.Set(nil)
		message.Set("")
	}

	return core.View{
		Style: core.Style{
			FlexGrow:   1,
			Direction:  core.Column,
			Background: canvas,
			PaddingEnv: core.EnvEdges{Top: core.EnvSafeArea, Left: core.EnvSafeArea, Right: core.EnvSafeArea},
		},
		Children: []core.Node{
			core.Dynamic(func(*core.Scope) core.Node {
				switch tab.Get() {
				case "calendar":
					return calendarScreen(cx, state, deck, listScope, heroPrev, heroDir, heroRoll, shiftMonthAnimated, selectDay, jumpToday, call, picker, openNew, openEdit)
				case "list":
					jumpToDay := func(day time.Time) {
						cx.PlayHaptic(core.HapticSelection)
						call(map[string]any{"type": "select-day", "date": float64(day.Unix())}, func(*appState, string) {
							listScope.Set("day")
							tab.Set("calendar")
						})
					}
					return listScreen(cx, state, rows, call, jumpToday, openNew, openEdit, jumpToDay)
				default:
					return settingsScreen(cx, state, call)
				}
			}),
			core.Dynamic(func(*core.Scope) core.Node {
				if text := message.Get(); text != "" {
					return core.View{
						Style: core.Style{
							Position:     core.Fixed,
							Left:         core.Pt(20),
							Right:        core.Pt(20),
							Bottom:       core.Pt(96),
							ZIndex:       15,
							Padding:      core.Symmetric(10, 14),
							Background:   core.RGB(0xfff1f2),
							CornerRadius: 14,
							BorderColor:  core.RGBA(0xd93848, 0.16),
							BorderWidth:  1,
							Shadows: []core.BoxShadow{
								{Offset: core.Point{X: 0, Y: 6}, Blur: 16, Color: core.RGBA(0x000000, 0.08)},
							},
						},
						Children: []core.Node{label(text, 12.5, true, dangerRed)},
					}
				}
				return core.View{}
			}),
			floatingBottomBar(cx, tab, openNew, state),
			core.Dynamic(func(*core.Scope) core.Node {
				if value := editor.Get(); value != nil {
					return editorScreen(cx, value, call, cancelEdit, message)
				}
				if picker.Get() {
					return monthPicker(cx, state.Get(), picker, call)
				}
				return core.View{}
			}),
		},
	}
}

func newEditor(cx *core.Scope, id, title, note string, date time.Time, category string, done, reminder bool) *editorState {
	return &editorState{
		ID:       id,
		Title:    core.NewSignal(cx, title),
		Note:     core.NewSignal(cx, note),
		Date:     core.NewSignal(cx, date),
		Category: core.NewSignal(cx, category),
		Done:     core.NewSignal(cx, done),
		Reminder: core.NewSignal(cx, reminder),
	}
}

func calendarScreen(
	cx *core.Scope,
	state *core.Signal[*appState],
	deck *calendarDeck,
	listScope *core.Signal[string],
	heroPrev *core.Signal[int],
	heroDir *core.Signal[int],
	heroRoll *core.AnimatedValue,
	onShiftMonth func(delta int, fromProgress float64),
	onSelectDay func(day time.Time),
	onJumpToday func(),
	call func(map[string]any, func(*appState, string)),
	picker *core.Signal[bool],
	openNew func(time.Time),
	openEdit func(task),
) core.Node {
	return core.Scroll{
		HideIndicator: true,
		Style:         core.Style{FlexGrow: 1},
		Children: []core.Node{
			core.View{
				Style: core.Style{
					Direction: core.Column,
					Gap:       10,
					Padding:   core.Edges{Top: 2, Right: 20, Bottom: 0, Left: 20},
				},
				Children: []core.Node{
					// 1. 顶部导航 + 居中 Hero 大数字（局部 Dynamic 仅响应 state/hero 变化）
					core.Dynamic(func(*core.Scope) core.Node {
						current := state.Get()
						month := current.month()
						selected := current.selected()
						pending, completed, total := current.monthPendingAndDone(month)
						now := time.Now()
						isCurrentMonth := sameMonth(month, now)

						var heroSubtitle string
						if total == 0 {
							if isCurrentMonth {
								heroSubtitle = "本月暂无待办"
							} else {
								heroSubtitle = fmt.Sprintf("%d月暂无待办", month.Month())
							}
						} else if pending == 0 {
							if isCurrentMonth {
								heroSubtitle = fmt.Sprintf("本月全部已完成 · 共 %d 项", total)
							} else {
								heroSubtitle = fmt.Sprintf("%d月全部已完成 · 共 %d 项", month.Month(), total)
							}
						} else if isCurrentMonth {
							heroSubtitle = fmt.Sprintf("本月待完成 · 已完成 %d / 共 %d 项", completed, total)
						} else {
							heroSubtitle = fmt.Sprintf("%d月待完成 · 已完成 %d / 共 %d 项", month.Month(), completed, total)
						}

						showTodayPill := !isCurrentMonth || !sameDay(selected, now)
						return core.View{
							Style: core.Style{Direction: core.Column, Gap: 4},
							Children: []core.Node{
								core.View{
									Style: core.Style{
										Direction:  core.Row,
										AlignItems: core.AlignCenter,
										Height:     core.Pt(36),
									},
									Children: []core.Node{
										base.Button{
											Label:   "今天",
											OnPress: func(core.PressEvent) { onJumpToday() },
											Style: core.Style{
												MinWidth:       core.Pt(48),
												Height:         core.Pt(32),
												Padding:        core.Symmetric(0, 12),
												CornerRadius:   16,
												AlignItems:     core.AlignCenter,
												JustifyContent: core.JustifyCenter,
												Background:     map[bool]core.Color{true: pillBg, false: core.RGBA(0x000000, 0)}[showTodayPill],
												Pressed:        &core.Style{Background: core.RGB(0xe5e7ec)},
											},
											Children: []core.Node{
												label("今天", 13.5, true, map[bool]core.Color{true: ink, false: muted}[showTodayPill]),
											},
										},
										core.View{
											Style: core.Style{FlexGrow: 1, AlignItems: core.AlignCenter},
											Children: []core.Node{
												core.Text{
													Content: "日历",
													Style: core.Style{
														FontSize:      17,
														FontWeight:    core.FontWeightSemibold,
														Color:         ink,
														LetterSpacing: -0.2,
													},
												},
											},
										},
										base.Button{
											Label:   "年月",
											OnPress: func(core.PressEvent) { cx.PlayHaptic(core.HapticLight); picker.Set(true) },
											Style: core.Style{
												Width:          core.Pt(36),
												Height:         core.Pt(36),
												CornerRadius:   18,
												AlignItems:     core.AlignCenter,
												JustifyContent: core.JustifyCenter,
												Pressed:        &core.Style{Background: pillBg},
											},
											Children: []core.Node{
												iconNode(svgMonthJump, 20, muted),
											},
										},
									},
								},
								heroCounterView(pending, heroPrev.Get(), heroDir.Get(), heroRoll, heroSubtitle),
							},
						}
					}),

					// 2. 实体金属螺旋装订台历卡片（外层稳定承载手势，内部局部翻页）
					calendarCard(cx, state, deck, onShiftMonth, onSelectDay, func() {
						cx.PlayHaptic(core.HapticLight)
						picker.Set(true)
					}),

					// 3. 底部待办区（复刻视频 Upcoming + By date ∨ 胶囊 + 清爽无框行）
					core.Dynamic(func(*core.Scope) core.Node {
						current := state.Get()
						scopeMode := listScope.Get()
						month := current.month()
						selected := current.selected()
						isCurrentMonth := sameMonth(month, time.Now())

						var sectionTitle string
						var sectionSub string
						var scopePillText string
						var displayItems []task
						showRelativeDate := false

						if scopeMode == "day" {
							sectionTitle = dayTitle(selected)
							if detail := current.LunarDetailByDay[dayKey(selected)]; detail != "" {
								sectionSub = detail
							} else if lunar := current.LunarByDay[dayKey(selected)]; lunar != "" {
								sectionSub = "农历" + lunar
							}
							scopePillText = "按当日"
							displayItems = current.dayItems(selected)
							sortTasks(displayItems)
						} else {
							if isCurrentMonth {
								sectionTitle = "近期日程"
							} else {
								sectionTitle = fmt.Sprintf("%d月日程", month.Month())
							}
							scopePillText = "按日期"
							displayItems = current.monthItems()
							sortTasks(displayItems)
							showRelativeDate = true
						}

						toggleScope := func() {
							cx.PlayHaptic(core.HapticSelection)
							if scopeMode == "month" {
								listScope.Set("day")
							} else {
								listScope.Set("month")
							}
						}

						var listBody core.Node
						if len(displayItems) == 0 {
							listBody = core.View{
								Style: core.Style{
									Direction:      core.Column,
									AlignItems:     core.AlignCenter,
									JustifyContent: core.JustifyCenter,
									Gap:            10,
									Padding:        core.Symmetric(22, 16),
								},
								Children: []core.Node{
									core.Text{
										Content: map[bool]string{true: "这一天还没有安排", false: "本月暂无待办事项"}[scopeMode == "day"],
										Style:   core.Style{FontSize: 14, FontWeight: core.FontWeightMedium, Color: muted},
									},
									base.Button{
										Label:   "添加待办",
										OnPress: func(core.PressEvent) { openNew(defaultDate(selected)) },
										Style: core.Style{
											Direction:      core.Row,
											AlignItems:     core.AlignCenter,
											JustifyContent: core.JustifyCenter,
											Gap:            6,
											Height:         core.Pt(36),
											Padding:        core.Symmetric(0, 16),
											Background:     pillBg,
											CornerRadius:   18,
											Pressed:        &core.Style{Background: core.RGB(0xe5e7ec)},
										},
										Children: []core.Node{
											iconNode(svgPlus, 14, ink),
											label("添加待办", 13.5, true, ink),
										},
									},
								},
							}
						} else {
							listBody = core.View{
								Style:    core.Style{Direction: core.Column, Gap: 2},
								Children: taskRows(cx, displayItems, showRelativeDate, openEdit, call),
							}
						}

						return core.View{
							Style: core.Style{Direction: core.Column, Gap: 10, Padding: core.Edges{Top: 4}},
							Children: []core.Node{
								core.View{
									Style: core.Style{Direction: core.Column, Gap: 3},
									Children: []core.Node{
										core.View{
											Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter},
											Children: []core.Node{
												core.Text{
													Content: sectionTitle,
													Style: core.Style{
														FontSize:      19,
														FontWeight:    core.FontWeightBold,
														Color:         ink,
														LetterSpacing: -0.3,
													},
												},
												core.View{Style: core.Style{FlexGrow: 1}},
												base.Button{
													TestID:  "scope-pill",
													Label:   scopePillText,
													OnPress: func(core.PressEvent) { toggleScope() },
													Style: core.Style{
														Direction:      core.Row,
														AlignItems:     core.AlignCenter,
														JustifyContent: core.JustifyCenter,
														Gap:            4,
														Height:         core.Pt(30),
														Padding:        core.Symmetric(0, 12),
														Background:     pillBg,
														CornerRadius:   15,
														Pressed:        &core.Style{Background: core.RGB(0xe5e7ec)},
													},
													Children: []core.Node{
														core.Text{
															Content: scopePillText,
															Style: core.Style{
																FontSize:   12.5,
																FontWeight: core.FontWeightMedium,
																Color:      core.RGB(0x52555e),
															},
														},
														iconNode(svgChevronDown, 12.5, muted),
													},
												},
											},
										},
										func() core.Node {
											if sectionSub != "" {
												return core.Text{
													Content: sectionSub,
													Style: core.Style{
														FontSize:   12,
														FontWeight: core.FontWeightNormal,
														Color:      mutedLight,
													},
												}
											}
											return core.View{}
										}(),
									},
								},
								listBody,
							},
						}
					}),

					// 底部留白，避免悬浮导航栏遮挡
					core.View{Style: core.Style{Height: core.Pt(118)}},
				},
			},
		},
	}
}

// heroCounterView 渲染顶部居中超大待办计数及垂直滚轮切换动画。
func heroCounterView(current, prev, dir int, roll *core.AnimatedValue, subtitle string) core.Node {
	sign := float64(dir)
	if sign == 0 {
		sign = 1
	}
	outY := core.Interpolate(roll, core.Interpolation{
		Input:       []float64{0, 1},
		Output:      []float64{0, -34 * sign},
		Extrapolate: core.ExtrapolateClamp,
	})
	outOpacity := core.Interpolate(roll, core.Interpolation{
		Input:       []float64{0, 0.55, 1},
		Output:      []float64{1, 0, 0},
		Extrapolate: core.ExtrapolateClamp,
	})
	inY := core.Interpolate(roll, core.Interpolation{
		Input:       []float64{0, 1},
		Output:      []float64{34 * sign, 0},
		Extrapolate: core.ExtrapolateClamp,
	})
	inOpacity := core.Interpolate(roll, core.Interpolation{
		Input:       []float64{0, 0.25, 1},
		Output:      []float64{0, 0.7, 1},
		Extrapolate: core.ExtrapolateClamp,
	})

	return core.View{
		Style: core.Style{
			Direction:      core.Column,
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
			Gap:            1,
			Padding:        core.Edges{Top: 0, Bottom: 2},
		},
		Children: []core.Node{
			core.View{
				Style: core.Style{
					Height:         core.Pt(50),
					MinWidth:       core.Pt(140),
					AlignItems:     core.AlignCenter,
					JustifyContent: core.JustifyCenter,
					Position:       core.Relative,
					Overflow:       core.Hidden,
				},
				Children: []core.Node{
					// 滚出旧数字
					core.View{
						Style: core.Style{
							Position:       core.Absolute,
							Top:            core.Pt(0),
							Bottom:         core.Pt(0),
							Left:           core.Pt(0),
							Right:          core.Pt(0),
							AlignItems:     core.AlignCenter,
							JustifyContent: core.JustifyCenter,
							PointerEvents:  core.PointerEventsNone,
							Animated: &core.AnimatedStyle{
								TranslateY: outY,
								Opacity:    outOpacity,
							},
						},
						Children: []core.Node{
							core.Text{
								Content: fmt.Sprintf("%d", prev),
								Style: core.Style{
									FontSize:      44,
									FontWeight:    core.FontWeightBold,
									Color:         ink,
									LetterSpacing: -1.5,
									FontVariant:   core.FontTabularNums,
									TextAlign:     core.TextAlignCenter,
								},
							},
						},
					},
					// 滚入新数字
					core.View{
						Style: core.Style{
							AlignItems:     core.AlignCenter,
							JustifyContent: core.JustifyCenter,
							Animated: &core.AnimatedStyle{
								TranslateY: inY,
								Opacity:    inOpacity,
							},
						},
						Children: []core.Node{
							core.Text{
								TestID:  "hero-pending-count",
								Content: fmt.Sprintf("%d", current),
								Style: core.Style{
									FontSize:      44,
									FontWeight:    core.FontWeightBold,
									Color:         ink,
									LetterSpacing: -1.5,
									FontVariant:   core.FontTabularNums,
									TextAlign:     core.TextAlignCenter,
								},
							},
						},
					},
				},
			},
			core.Text{
				Content: subtitle,
				Style: core.Style{
					FontSize:   13,
					FontWeight: core.FontWeightNormal,
					Color:      muted,
					TextAlign:  core.TextAlignCenter,
				},
			},
		},
	}
}

func listScreen(
	cx *core.Scope,
	state *core.Signal[*appState],
	entries *core.Collection[string, listEntry],
	call func(map[string]any, func(*appState, string)),
	onJumpToday func(),
	openNew func(time.Time),
	openEdit func(task),
	jumpToDay func(time.Time),
) core.Node {
	return core.View{
		Style: core.Style{FlexGrow: 1, Direction: core.Column},
		Children: []core.Node{
			core.Dynamic(func(*core.Scope) core.Node {
				current := state.Get()
				completed := 0
				for _, item := range current.Items {
					if item.Done {
						completed++
					}
				}
				pending := len(current.Items) - completed
				return core.View{
					Style: core.Style{Direction: core.Column, Gap: 14, Padding: core.Edges{Top: 12, Right: 20, Bottom: 8, Left: 20}},
					Children: []core.Node{
						core.View{
							Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter},
							Children: []core.Node{
								core.View{
									Style: core.Style{FlexGrow: 1, Direction: core.Column, Gap: 2},
									Children: []core.Node{
										core.Text{Content: "清单", Style: core.Style{FontSize: 28, FontWeight: core.FontWeightBold, Color: ink, LetterSpacing: -0.5}},
										core.Text{Content: fmt.Sprintf("共 %d 项 · 已完成 %d", len(current.Items), completed), Style: core.Style{FontSize: 13, Color: muted}},
									},
								},
								base.Button{
									Label:   "今天",
									OnPress: func(core.PressEvent) { onJumpToday() },
									Style: core.Style{
										Height:         core.Pt(32),
										Padding:        core.Symmetric(0, 12),
										Background:     pillBg,
										CornerRadius:   16,
										AlignItems:     core.AlignCenter,
										JustifyContent: core.JustifyCenter,
									},
									Children: []core.Node{label("今天", 13, true, ink)},
								},
							},
						},
						core.View{
							Style: core.Style{Direction: core.Row, Gap: 10},
							Children: []core.Node{
								statCard("待完成", fmt.Sprintf("%d", pending), core.RGB(0xf2f5ff), accent),
								statCard("已完成", fmt.Sprintf("%d", completed), core.RGB(0xedf9f2), doneGreen),
							},
						},
					},
				}
			}),
			core.List{
				Count: entries.Len,
				Key:   func(index int) any { return entries.KeyAt(index) },
				RowType: func(index int) any {
					if strings.HasPrefix(entries.KeyAt(index), "day-") {
						return "day"
					}
					return "task"
				},
				EstimatedSize: 66,
				Gap:           2,
				HideIndicator: true,
				Style:         core.Style{FlexGrow: 1, Padding: core.Symmetric(6, 20)},
				Empty:         emptyTaskState(func() { openNew(defaultDate(time.Now())) }),
				Footer:        core.View{Style: core.Style{Height: core.Pt(118)}},
				Row: func(_ *core.Scope, row core.ListRow) core.Node {
					return core.Dynamic(func(*core.Scope) core.Node {
						entry, ok := entries.Get(entries.KeyAt(row.Index()))
						if !ok {
							return core.View{}
						}
						if entry.Header {
							return base.Button{
								Label:   dayTitle(entry.Day),
								OnPress: func(core.PressEvent) { jumpToDay(entry.Day) },
								Style: core.Style{
									Width:      core.Pct(100),
									Direction:  core.Row,
									AlignItems: core.AlignCenter,
									MinHeight:  core.Pt(36),
									Padding:    core.Edges{Top: 10, Bottom: 2},
								},
								Children: []core.Node{
									core.Text{Content: dayTitle(entry.Day), Style: core.Style{FontSize: 15.5, FontWeight: core.FontWeightBold, Color: ink}},
									core.View{Style: core.Style{FlexGrow: 1}},
									core.Text{Content: fmt.Sprintf("%d 项", entry.Count), Style: core.Style{FontSize: 12, Color: mutedLight}},
								},
							}
						}
						return taskRow(cx, entry.Task, false, openEdit, call)
					})
				},
			},
		},
	}
}

// base.Switch 本身不带尺寸与配色，需显式给出轨道和滑块样式才会渲染出来。
func toggleSwitch(label, testID string, checked func() bool, onChange func(bool)) base.Switch {
	return base.Switch{
		Label:    label,
		TestID:   testID,
		Checked:  checked,
		OnChange: onChange,
		TrackStyle: core.Style{
			Width:        core.Pt(44),
			Height:       core.Pt(26),
			Padding:      core.All(2),
			CornerRadius: 13,
		},
		TrackStyleFunc: func() core.Style {
			return core.Style{
				Background: core.RGB(0xd9dbe1),
				Checked:    &core.Style{Background: accent, AlignItems: core.AlignEnd},
			}
		},
		ThumbStyle: core.Style{
			Width:        core.Pt(22),
			Height:       core.Pt(22),
			CornerRadius: 11,
		},
		ThumbStyleFunc: func() core.Style {
			return core.Style{
				Background: paper,
				Shadows:    []core.BoxShadow{{Offset: core.Point{X: 0, Y: 1}, Blur: 3, Color: core.RGBA(0x000000, 0.18)}},
			}
		},
	}
}

func settingsScreen(cx *core.Scope, state *core.Signal[*appState], call func(map[string]any, func(*appState, string))) core.Node {
	return core.Dynamic(func(*core.Scope) core.Node {
		current := state.Get()
		return core.View{
			Style: core.Style{FlexGrow: 1, Direction: core.Column, Gap: 18, Padding: core.Edges{Top: 12, Right: 20, Bottom: 20, Left: 20}},
			Children: []core.Node{
				core.Text{Content: "设置", Style: core.Style{FontSize: 28, FontWeight: core.FontWeightBold, Color: ink, LetterSpacing: -0.5}},
				core.View{
					Style: core.Style{
						Direction:    core.Row,
						AlignItems:   core.AlignCenter,
						Gap:          12,
						Padding:      core.Symmetric(14, 16),
						Background:   paper,
						CornerRadius: 18,
						BorderColor:  divider,
						BorderWidth:  0.6,
						Shadows: []core.BoxShadow{
							{Offset: core.Point{X: 0, Y: 4}, Blur: 14, Color: core.RGBA(0x0f172a, 0.04)},
						},
					},
					Children: []core.Node{
						core.View{
							Style: core.Style{
								Width:          core.Pt(34),
								Height:         core.Pt(34),
								CornerRadius:   10,
								Background:     core.RGB(0xf0f4ff),
								AlignItems:     core.AlignCenter,
								JustifyContent: core.JustifyCenter,
							},
							Children: []core.Node{iconNode(svgLunarMoon, 18, accent)},
						},
						core.View{
							Style: core.Style{FlexGrow: 1, Direction: core.Column, Gap: 1},
							Children: []core.Node{
								core.Text{Content: "显示农历与节气", Style: core.Style{FontSize: 15, FontWeight: core.FontWeightSemibold, Color: ink}},
								core.Text{Content: "在日历日期下方展示农历与二十四节气", Style: core.Style{FontSize: 12, Color: muted}},
							},
						},
						toggleSwitch("在日历格子上显示农历", "show-lunar-switch", func() bool { return current.ShowLunar }, func(value bool) {
							cx.PlayHaptic(core.HapticSelection)
							call(map[string]any{"type": "show-lunar", "value": value}, nil)
						}),
					},
				},
				core.View{
					Style: core.Style{
						Direction:    core.Row,
						AlignItems:   core.AlignCenter,
						Gap:          12,
						Padding:      core.Symmetric(14, 16),
						Background:   paper,
						CornerRadius: 18,
						BorderColor:  divider,
						BorderWidth:  0.6,
						Shadows: []core.BoxShadow{
							{Offset: core.Point{X: 0, Y: 4}, Blur: 14, Color: core.RGBA(0x0f172a, 0.04)},
						},
					},
					Children: []core.Node{
						core.View{
							Style: core.Style{
								Width:          core.Pt(34),
								Height:         core.Pt(34),
								CornerRadius:   10,
								Background:     core.RGB(0xfff4e5),
								AlignItems:     core.AlignCenter,
								JustifyContent: core.JustifyCenter,
							},
							Children: []core.Node{iconNode(svgSparkle, 18, core.RGB(0xee8a1f))},
						},
						core.View{
							Style: core.Style{FlexGrow: 1, Direction: core.Column, Gap: 1},
							Children: []core.Node{
								core.Text{Content: "显示节日", Style: core.Style{FontSize: 15, FontWeight: core.FontWeightSemibold, Color: ink}},
								core.Text{Content: "在日历日期下方展示传统与公历节日", Style: core.Style{FontSize: 12, Color: muted}},
							},
						},
						toggleSwitch("在日历格子上显示节日", "show-festival-switch", func() bool { return current.ShowFestival }, func(value bool) {
							cx.PlayHaptic(core.HapticSelection)
							call(map[string]any{"type": "show-festival", "value": value}, nil)
						}),
					},
				},
			},
		}
	})
}

func editorScreen(cx *core.Scope, current *editorState, call func(map[string]any, func(*appState, string)), cancel func(), message *core.Signal[string]) core.Node {
	fields := []core.Node{
		fieldLabel("标题"),
		core.Input{
			TestID:      "task-title",
			Label:       "标题",
			Value:       current.Title.Get,
			OnChange:    current.Title.Set,
			Placeholder: "输入待办事项",
			AutoFocus:   current.ID == "",
			Style:       inputStyle(),
		},
		fieldLabel("日期与时间"),
		base.DatePicker{
			TestID: "task-date",
			Label:  "日期与时间",
			Value:  func() base.DateValue { return dateValue(current.Date.Get()) },
			OnChange: func(value base.DateValue) {
				if value.IsSet() {
					current.Date.Set(localDate(value.Start))
				}
			},
			DateFormat:    "%Y-%m-%d %H:%M",
			TimePrecision: base.TimeMinute,
			Presentation:  base.PresentSheet,
			Style: core.Style{
				Width:        core.Pct(100),
				Height:       core.Pt(48),
				Padding:      core.Symmetric(10, 14),
				Background:   paper,
				CornerRadius: 14,
				BorderColor:  divider,
				BorderWidth:  0.6,
				Color:        ink,
			},
			Trigger: core.Text{
				ContentFunc: func() string { return current.Date.Get().Format("2006年1月2日  15:04") },
				Style: core.Style{
					FontSize:    15,
					FontWeight:  core.FontWeightSemibold,
					Color:       ink,
					FontVariant: core.FontTabularNums,
				},
			},
		},
		fieldLabel("分类"),
		core.Dynamic(func(*core.Scope) core.Node {
			return core.View{
				Style:    core.Style{Direction: core.Row, Wrap: core.Wrap, Gap: 8},
				Children: categoryButtons(cx, current.Category.Get(), current.Category.Set),
			}
		}),
		core.View{
			Style: core.Style{
				Direction:    core.Row,
				AlignItems:   core.AlignCenter,
				Gap:          10,
				Padding:      core.Symmetric(12, 14),
				Background:   paper,
				CornerRadius: 14,
				BorderColor:  divider,
				BorderWidth:  0.6,
			},
			Children: []core.Node{
				iconNode(svgBell, 18, muted),
				core.View{
					Style:    core.Style{FlexGrow: 1},
					Children: []core.Node{core.Text{Content: "到时提醒", Style: core.Style{FontSize: 15, FontWeight: core.FontWeightSemibold, Color: ink}}},
				},
				toggleSwitch("到时提醒", "reminder-switch", current.Reminder.Get, current.Reminder.Set),
			},
		},
		fieldLabel("备注"),
		core.Input{
			TestID:      "task-note",
			Label:       "备注",
			Value:       current.Note.Get,
			OnChange:    current.Note.Set,
			Placeholder: "补充细节或说明",
			Multiline:   true,
			Style: core.Style{
				MinHeight:    core.Pt(88),
				Padding:      core.All(14),
				Background:   paper,
				CornerRadius: 14,
				BorderColor:  divider,
				BorderWidth:  0.6,
				Color:        ink,
			},
		},
		core.Text{ContentFunc: message.Get, Style: core.Style{Color: dangerRed, FontSize: 12}},
		base.Button{
			Label:    "保存",
			Disabled: func() bool { return strings.TrimSpace(current.Title.Get()) == "" },
			OnPress: func(core.PressEvent) {
				cx.PlayHaptic(core.HapticSuccess)
				call(map[string]any{
					"type":     "save",
					"id":       current.ID,
					"title":    strings.TrimSpace(current.Title.Get()),
					"note":     current.Note.Get(),
					"date":     float64(current.Date.Get().Unix()),
					"category": current.Category.Get(),
					"done":     current.Done.Get(),
					"reminder": current.Reminder.Get(),
				}, func(*appState, string) { cancel() })
			},
			Style: core.Style{
				Width:          core.Pct(100),
				Height:         core.Pt(50),
				Background:     ink,
				CornerRadius:   15,
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifyCenter,
				Disabled:       &core.Style{Background: core.RGB(0xc8cad0)},
				Pressed:        &core.Style{Transform: core.Transform{Scale: 0.985}},
			},
			Children: []core.Node{label("保存", 16, true, paper)},
		},
	}
	if current.ID != "" {
		fields = append(fields, base.Button{
			Label: "删除待办",
			OnPress: func(core.PressEvent) {
				cx.PlayHaptic(core.HapticWarning)
				call(map[string]any{"type": "delete", "id": current.ID}, func(*appState, string) { cancel() })
			},
			Style: core.Style{
				Width:          core.Pct(100),
				Height:         core.Pt(46),
				Background:     core.RGB(0xfff1f2),
				CornerRadius:   15,
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifyCenter,
			},
			Children: []core.Node{label("删除待办", 15, true, dangerRed)},
		})
	}
	return core.View{
		Style: core.Style{
			Position:   core.Fixed,
			Left:       core.Pt(0),
			Right:      core.Pt(0),
			Top:        core.Pt(0),
			Bottom:     core.Pt(0),
			ZIndex:     30,
			Background: canvas,
			PaddingEnv: core.EnvAll(core.EnvSafeArea),
		},
		Children: []core.Node{
			core.Scroll{
				HideIndicator: true,
				Style:         core.Style{FlexGrow: 1},
				Children: []core.Node{
					core.View{
						Style: core.Style{Direction: core.Column, Gap: 12, Padding: core.Symmetric(12, 20)},
						Children: append([]core.Node{
							core.View{
								Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Height: core.Pt(40)},
								Children: []core.Node{
									textButton("取消", cancel, muted),
									core.View{
										Style: core.Style{FlexGrow: 1, AlignItems: core.AlignCenter},
										Children: []core.Node{
											label(map[bool]string{true: "新建待办", false: "编辑待办"}[current.ID == ""], 17, true, ink),
										},
									},
									core.View{Style: core.Style{Width: core.Pt(44)}},
								},
							},
						}, fields...),
					},
				},
			},
		},
	}
}

func monthPicker(cx *core.Scope, state *appState, picker *core.Signal[bool], call func(map[string]any, func(*appState, string))) core.Node {
	month := state.month()
	rows := make([]core.Node, 0, 3)
	for r := range 3 {
		cols := make([]core.Node, 0, 4)
		for c := range 4 {
			monthNumber := r*4 + c + 1
			isCurrent := int(month.Month()) == monthNumber
			bg := pillBg
			fg := ink
			if isCurrent {
				bg = ink
				fg = paper
			}
			cols = append(cols, base.Button{
				Label: fmt.Sprintf("%d月", monthNumber),
				OnPress: func(core.PressEvent) {
					cx.PlayHaptic(core.HapticSelection)
					call(map[string]any{"type": "pick-month", "year": month.Year(), "month": monthNumber}, func(*appState, string) {
						picker.Set(false)
					})
				},
				Style: core.Style{
					FlexGrow:       1,
					FlexBasis:      core.Pt(0),
					Height:         core.Pt(42),
					Background:     bg,
					CornerRadius:   12,
					AlignItems:     core.AlignCenter,
					JustifyContent: core.JustifyCenter,
					Pressed:        &core.Style{Transform: core.Transform{Scale: 0.95}},
				},
				Children: []core.Node{label(fmt.Sprintf("%d月", monthNumber), 14, true, fg)},
			})
		}
		rows = append(rows, core.View{Style: core.Style{Direction: core.Row, Gap: 8}, Children: cols})
	}

	return core.View{
		Style: core.Style{
			Position:       core.Fixed,
			Top:            core.Pt(0),
			Right:          core.Pt(0),
			Bottom:         core.Pt(0),
			Left:           core.Pt(0),
			Width:          core.Pct(100),
			Height:         core.Pct(100),
			ZIndex:         25,
			Background:     core.RGBA(0x0f141e, 0.24),
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
			Padding:        core.Symmetric(20, 24),
		},
		OnPress: func(core.PressEvent) { picker.Set(false) },
		Children: []core.Node{
			core.View{
				OnPress: func(core.PressEvent) {},
				Style: core.Style{
					Width:        core.Pct(100),
					Direction:    core.Column,
					Gap:          14,
					Padding:      core.All(20),
					Background:   paper,
					CornerRadius: 24,
					Shadows: []core.BoxShadow{
						{Offset: core.Point{X: 0, Y: 16}, Blur: 36, Color: core.RGBA(0x0f172a, 0.16)},
					},
				},
				Children: []core.Node{
					core.View{
						Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter},
						Children: []core.Node{
							monthChevronButton("上一年", svgChevronLeft, func() {
								cx.PlayHaptic(core.HapticSelection)
								call(map[string]any{"type": "pick-year", "delta": -1}, nil)
							}),
							core.View{
								Style:    core.Style{FlexGrow: 1, AlignItems: core.AlignCenter},
								Children: []core.Node{label(fmt.Sprintf("%d年", month.Year()), 18, true, ink)},
							},
							monthChevronButton("下一年", svgChevronRight, func() {
								cx.PlayHaptic(core.HapticSelection)
								call(map[string]any{"type": "pick-year", "delta": 1}, nil)
							}),
						},
					},
					core.View{Style: core.Style{Direction: core.Column, Gap: 8}, Children: rows},
					base.Button{
						Label:   "取消",
						OnPress: func(core.PressEvent) { picker.Set(false) },
						Style: core.Style{
							Width:          core.Pct(100),
							Height:         core.Pt(40),
							CornerRadius:   12,
							AlignItems:     core.AlignCenter,
							JustifyContent: core.JustifyCenter,
						},
						Children: []core.Node{label("关闭", 14, true, muted)},
					},
				},
			},
		},
	}
}

// floatingBottomBar 渲染 iOS 26 悬浮磨砂毛玻璃胶囊导航栏 + 底部列表柔和渐隐羽化。
func floatingBottomBar(cx *core.Scope, tab *core.Signal[string], openNew func(time.Time), state *core.Signal[*appState]) core.Node {
	items := []struct {
		id, title string
		icon      *core.SVG
	}{
		{"list", "清单", svgListTab},
		{"calendar", "日历", svgCalendarTab},
		{"settings", "设置", svgSettingsTab},
	}

	return core.View{
		Style: core.Style{
			Position:      core.Fixed,
			Left:          core.Pt(0),
			Right:         core.Pt(0),
			Bottom:        core.Pt(0),
			Width:         core.Pct(100),
			ZIndex:        12,
			Direction:     core.Column,
			PointerEvents: core.PointerEventsBoxNone,
			Padding:       core.Edges{Top: 22, Right: 20, Bottom: 10, Left: 20},
			PaddingEnv:    core.EnvEdges{Bottom: core.EnvSafeArea},
			Gradients: []core.Gradient{{
				Kind:  core.GradientLinear,
				Angle: 180,
				Stops: []core.ColorStop{
					{Color: core.RGBA(0xfafafb, 0.0), At: core.Pct(0)},
					{Color: core.RGBA(0xfafafb, 0.88), At: core.Pct(50)},
					{Color: core.RGBA(0xfafafb, 1.0), At: core.Pct(100)},
				},
			}},
		},
		Children: []core.Node{
			core.View{
				Style: core.Style{
					Width:      core.Pct(100),
					Direction:  core.Row,
					AlignItems: core.AlignCenter,
					Gap:        10,
				},
				Children: []core.Node{
					core.Dynamic(func(*core.Scope) core.Node {
						activeTab := tab.Get()
						buttons := make([]core.Node, 0, len(items))
						for _, item := range items {
							entry := item
							active := activeTab == entry.id
							var bg core.Color
							fg := muted
							if active {
								bg = paper
								fg = ink
							}
							var sh []core.BoxShadow
							if active {
								sh = []core.BoxShadow{{Offset: core.Point{X: 0, Y: 2}, Blur: 6, Color: core.RGBA(0x000000, 0.08)}}
							}
							buttons = append(buttons, base.Button{
								Label: entry.title,
								OnPress: func(core.PressEvent) {
									cx.PlayHaptic(core.HapticSelection)
									tab.Set(entry.id)
								},
								Style: core.Style{
									FlexGrow:       1,
									FlexBasis:      core.Pt(0),
									Height:         core.Pt(46),
									Direction:      core.Column,
									AlignItems:     core.AlignCenter,
									JustifyContent: core.JustifyCenter,
									Gap:            2,
									Background:     bg,
									CornerRadius:   23,
									Shadows:        sh,
								},
								Children: []core.Node{
									iconNode(entry.icon, 18, fg),
									core.Text{
										Content: entry.title,
										Style:   core.Style{FontSize: 10, FontWeight: core.FontWeightSemibold, Color: fg},
									},
								},
							})
						}
						return core.View{
							Style: core.Style{
								FlexGrow:         1,
								Direction:        core.Row,
								Gap:              3,
								Padding:          core.All(4),
								Background:       core.RGBA(0xeeeeef, 0.85),
								GlassEffect:      core.GlassRegular,
								BackdropMaterial: core.BackdropThin,
								CornerRadius:     27,
								BorderColor:      core.RGBA(0xffffff, 0.7),
								BorderWidth:      0.6,
								Shadows: []core.BoxShadow{
									{Offset: core.Point{X: 0, Y: 8}, Blur: 22, Color: core.RGBA(0x0f172a, 0.09)},
								},
							},
							Children: buttons,
						}
					}),
					base.Button{
						Label: "新建待办",
						OnPress: func(core.PressEvent) {
							date := state.Get().selected()
							if tab.Get() != "calendar" {
								date = time.Now()
							}
							openNew(defaultDate(date))
						},
						Style: core.Style{
							Width:          core.Pt(54),
							Height:         core.Pt(54),
							AlignItems:     core.AlignCenter,
							JustifyContent: core.JustifyCenter,
							Background:     ink,
							CornerRadius:   27,
							Shadows: []core.BoxShadow{
								{Offset: core.Point{X: 0, Y: 8}, Blur: 20, Color: core.RGBA(0x111216, 0.24)},
							},
							Pressed: &core.Style{Transform: core.Transform{Scale: 0.93}},
						},
						Children: []core.Node{iconNode(svgPlus, 23, paper)},
					},
				},
			},
		},
	}
}

func taskRows(cx *core.Scope, items []task, showRelativeDate bool, openEdit func(task), call func(map[string]any, func(*appState, string))) []core.Node {
	nodes := make([]core.Node, 0, len(items))
	for _, item := range items {
		nodes = append(nodes, taskRow(cx, item, showRelativeDate, openEdit, call))
	}
	return nodes
}

// taskRow 采用视频原型同款极简无边框行：左侧彩色渐变圆角矢量图标 + 中间双行信息 + 右侧时间与轻量勾选圆钮。
func taskRow(cx *core.Scope, entry task, showRelativeDate bool, openEdit func(task), call func(map[string]any, func(*appState, string))) core.Node {
	topHex, bottomHex := categoryGradient(entry.Category)
	date := time.Unix(int64(entry.Date), 0).In(time.Local)

	titleColor := ink
	iconOpacity := core.Alpha(1.0)
	if entry.Done {
		titleColor = muted
		iconOpacity = core.Alpha(0.55)
	}

	var subtitle string
	if showRelativeDate {
		subtitle = relativeDayLabel(date)
	} else {
		subtitle = categoryTitle(entry.Category)
		if strings.TrimSpace(entry.Note) != "" {
			subtitle = subtitle + " · " + strings.TrimSpace(entry.Note)
		}
	}

	subChildren := []core.Node{
		core.Text{
			Content:  subtitle,
			MaxLines: 1,
			Style: core.Style{
				FontSize:   12.5,
				FontWeight: core.FontWeightNormal,
				Color:      muted,
			},
		},
	}
	if entry.Reminder {
		subChildren = append(subChildren, iconNode(svgBell, 11.5, core.RGB(categoryColor(entry.Category))))
	}

	checkBG := core.RGBA(0x000000, 0)
	checkBorder := core.RGB(0xd1d4dc)
	var checkIcon core.Node = core.View{}
	if entry.Done {
		checkBG = doneGreen
		checkBorder = doneGreen
		checkIcon = iconNode(svgCheck, 13, paper)
	}

	return core.View{
		TestID:  "task-" + entry.ID,
		OnPress: func(core.PressEvent) { openEdit(entry) },
		Style: core.Style{
			Direction:    core.Row,
			AlignItems:   core.AlignCenter,
			Gap:          13,
			Padding:      core.Symmetric(10, 4),
			CornerRadius: 14,
			Pressed:      &core.Style{Background: core.RGBA(0x000000, 0.035)},
		},
		Children: []core.Node{
			// 左侧彩色渐变圆角图标方牌（与日历格完全同源）
			core.View{
				Style: core.Style{
					Width:          core.Pt(40),
					Height:         core.Pt(40),
					CornerRadius:   12,
					AlignItems:     core.AlignCenter,
					JustifyContent: core.JustifyCenter,
					Background:     core.RGB(bottomHex),
					Opacity:        iconOpacity,
					Gradients: []core.Gradient{{
						Kind:  core.GradientLinear,
						Angle: 155,
						Stops: []core.ColorStop{
							{Color: core.RGB(topHex), At: core.Pct(0)},
							{Color: core.RGB(bottomHex), At: core.Pct(100)},
						},
					}},
					Shadows: []core.BoxShadow{
						{Offset: core.Point{X: 0, Y: 3}, Blur: 8, Color: core.RGBA(bottomHex, 0.22)},
					},
				},
				Children: []core.Node{
					iconNode(categorySVG(entry.Category), 19, paper),
				},
			},
			// 中间标题 + 副行
			core.View{
				Style: core.Style{FlexGrow: 1, Direction: core.Column, Gap: 2},
				Children: []core.Node{
					core.Text{
						Content:  entry.Title,
						MaxLines: 1,
						Style: core.Style{
							FontSize:   15.5,
							FontWeight: core.FontWeightSemibold,
							Color:      titleColor,
						},
					},
					core.View{
						Style:    core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 5},
						Children: subChildren,
					},
				},
			},
			// 右侧时间 + 轻量圆形完成勾选按钮
			core.View{
				Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 10},
				Children: []core.Node{
					core.Text{
						Content: date.Format("15:04"),
						Style: core.Style{
							FontSize:    14,
							FontWeight:  core.FontWeightSemibold,
							Color:       map[bool]core.Color{true: mutedLight, false: ink}[entry.Done],
							FontVariant: core.FontTabularNums,
						},
					},
					base.Button{
						Label: map[bool]string{true: "标记为未完成", false: "标记为已完成"}[entry.Done],
						OnPress: func(core.PressEvent) {
							if entry.Done {
								cx.PlayHaptic(core.HapticSelection)
							} else {
								cx.PlayHaptic(core.HapticSuccess)
							}
							call(map[string]any{"type": "toggle", "id": entry.ID}, nil)
						},
						Style: core.Style{
							Width:          core.Pt(32),
							Height:         core.Pt(32),
							AlignItems:     core.AlignCenter,
							JustifyContent: core.JustifyCenter,
							Pressed:        &core.Style{Transform: core.Transform{Scale: 0.9}},
						},
						Children: []core.Node{
							core.View{
								Style: core.Style{
									Width:          core.Pt(22),
									Height:         core.Pt(22),
									CornerRadius:   11,
									Background:     checkBG,
									BorderColor:    checkBorder,
									BorderWidth:    1.6,
									AlignItems:     core.AlignCenter,
									JustifyContent: core.JustifyCenter,
								},
								Children: []core.Node{checkIcon},
							},
						},
					},
				},
			},
		},
	}
}

func categoryButtons(cx *core.Scope, selected string, onSelect func(string)) []core.Node {
	buttons := make([]core.Node, 0, len(categories))
	for _, category := range categories {
		value := category
		isSelected := value == selected
		bg := paper
		fg := ink
		iconColor := core.RGB(categoryColor(value))
		border := divider
		if isSelected {
			bg = core.RGB(categoryColor(value))
			fg = paper
			iconColor = paper
			border = bg
		}
		buttons = append(buttons, base.Button{
			Label: categoryTitle(value),
			OnPress: func(core.PressEvent) {
				cx.PlayHaptic(core.HapticSelection)
				onSelect(value)
			},
			Style: core.Style{
				Direction:      core.Row,
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifyCenter,
				Gap:            6,
				Padding:        core.Symmetric(9, 13),
				Background:     bg,
				CornerRadius:   18,
				BorderColor:    border,
				BorderWidth:    1,
			},
			Children: []core.Node{
				iconNode(categorySVG(value), 14, iconColor),
				label(categoryTitle(value), 13, true, fg),
			},
		})
	}
	return buttons
}

func dayTitle(day time.Time) string {
	weekdays := []string{"周日", "周一", "周二", "周三", "周四", "周五", "周六"}
	return fmt.Sprintf("%d月%d日 %s", day.Month(), day.Day(), weekdays[day.Weekday()])
}

func statCard(title, value string, background, color core.Color) core.Node {
	return core.View{
		Style: core.Style{
			FlexGrow:     1,
			FlexBasis:    core.Pt(0),
			Direction:    core.Column,
			Gap:          4,
			Padding:      core.Symmetric(12, 14),
			Background:   background,
			CornerRadius: 16,
		},
		Children: []core.Node{
			core.Text{Content: title, Style: core.Style{FontSize: 12, FontWeight: core.FontWeightMedium, Color: color}},
			core.Text{Content: value, Style: core.Style{FontSize: 22, FontWeight: core.FontWeightBold, Color: color, FontVariant: core.FontTabularNums}},
		},
	}
}

func emptyTaskState(add func()) core.Node {
	return core.View{
		Style: core.Style{
			Direction:  core.Column,
			AlignItems: core.AlignCenter,
			Gap:        10,
			Padding:    core.Symmetric(32, 20),
		},
		Children: []core.Node{
			label("还没有待办事项", 15, true, muted),
			base.Button{
				Label:   "添加待办",
				OnPress: func(core.PressEvent) { add() },
				Style: core.Style{
					Height:         core.Pt(38),
					Padding:        core.Symmetric(0, 18),
					Background:     ink,
					CornerRadius:   19,
					AlignItems:     core.AlignCenter,
					JustifyContent: core.JustifyCenter,
				},
				Children: []core.Node{label("添加待办", 13.5, true, paper)},
			},
		},
	}
}

func fieldLabel(text string) core.Node {
	return core.Text{
		Content: text,
		Style: core.Style{
			FontSize:   12.5,
			FontWeight: core.FontWeightSemibold,
			Color:      muted,
			Padding:    core.Edges{Left: 2},
		},
	}
}

func textButton(text string, action func(), color core.Color) core.Node {
	return base.Button{
		Label:   text,
		OnPress: func(core.PressEvent) { action() },
		Style: core.Style{
			MinWidth:       core.Pt(44),
			MinHeight:      core.Pt(36),
			Padding:        core.Symmetric(5, 8),
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
		},
		Children: []core.Node{label(text, 15, true, color)},
	}
}

func label(text string, size float32, bold bool, color core.Color) core.Node {
	weight := core.FontWeightNormal
	if bold {
		weight = core.FontWeightSemibold
	}
	return core.Text{
		Content: text,
		Style:   core.Style{FontSize: core.Points(size), FontWeight: weight, Color: color, TextAlign: core.TextAlignCenter},
	}
}

func dateValue(date time.Time) base.DateValue {
	return base.DateValue{Start: time.Date(date.Year(), date.Month(), date.Day(), date.Hour(), date.Minute(), 0, 0, time.UTC)}
}

func localDate(date time.Time) time.Time {
	return time.Date(date.Year(), date.Month(), date.Day(), date.Hour(), date.Minute(), date.Second(), 0, time.Local)
}

func inputStyle() core.Style {
	return core.Style{
		MinHeight:    core.Pt(48),
		Padding:      core.Symmetric(10, 14),
		Background:   paper,
		CornerRadius: 14,
		BorderColor:  divider,
		BorderWidth:  0.6,
		Color:        ink,
	}
}

func defaultDate(day time.Time) time.Time {
	now := time.Now()
	if day.Year() == now.Year() && day.YearDay() == now.YearDay() {
		return now.Truncate(time.Hour).Add(time.Hour)
	}
	return time.Date(day.Year(), day.Month(), day.Day(), 9, 0, 0, 0, day.Location())
}

func jsonUnmarshal(value string, output any) error { return json.Unmarshal([]byte(value), output) }
