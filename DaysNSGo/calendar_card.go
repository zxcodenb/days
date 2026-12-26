package main

import (
	"fmt"
	"math"
	"time"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
)

// calendarDeck 管理台历纸页的 3D 翻页与跟手拖拽状态。
type calendarDeck struct {
	flipProgress *core.AnimatedValue // 0 = 平面静止，1 = 完整翻过顶部装订环
	flipDir      *core.Signal[int]   // 0 = 静止，+1 = 向上翻去下月，-1 = 向下翻回上月
	leavingMonth *core.Signal[time.Time]
	dragging     bool
	dragDir      int
	lastProgress float64
	animRun      *core.AnimationRun
}

func newCalendarDeck(cx *core.Scope) *calendarDeck {
	return &calendarDeck{
		flipProgress: core.NewAnimatedValue(cx, 0),
		flipDir:      core.NewSignal(cx, 0),
		leavingMonth: core.NewSignal(cx, time.Time{}),
	}
}

func (d *calendarDeck) stopAnim() {
	if d.animRun != nil {
		d.animRun.Stop()
		d.animRun = nil
	}
}

// startFlip 在宿主已提交新月份之后，启动从 oldMonth 到当前月的 3D 台历翻页动画。
func (d *calendarDeck) startFlip(cx *core.Scope, oldMonth time.Time, delta int, fromProgress float64) {
	if delta == 0 {
		return
	}
	d.stopAnim()
	cx.PlayHaptic(core.HapticLight)

	d.leavingMonth.Set(oldMonth)
	d.flipDir.Set(delta)

	if delta > 0 {
		start := clampFloat(fromProgress, 0, 0.92)
		d.flipProgress.Set(start)
		dur := time.Duration(math.Max(180, (1.0-start)*460)) * time.Millisecond
		d.animRun = cx.StartAnimation(core.Timing(d.flipProgress, 1, core.TimingConfig{
			Duration: dur,
			Easing:   core.BezierEasing(core.Curve{X1: 0.22, Y1: 0.68, X2: 0.25, Y2: 1.0}),
		}), func(finished bool) {
			if finished {
				d.flipDir.Set(0)
				d.leavingMonth.Set(time.Time{})
				d.flipProgress.Set(0)
			}
		})
	} else {
		start := clampFloat(fromProgress, 0.08, 1.0)
		d.flipProgress.Set(start)
		dur := time.Duration(math.Max(200, start*440)) * time.Millisecond
		d.animRun = cx.StartAnimation(core.Timing(d.flipProgress, 0, core.TimingConfig{
			Duration: dur,
			Easing:   core.BezierEasing(core.Curve{X1: 0.18, Y1: 0.78, X2: 0.22, Y2: 1.0}),
		}), func(finished bool) {
			if finished {
				d.flipDir.Set(0)
				d.leavingMonth.Set(time.Time{})
				d.flipProgress.Set(0)
			}
		})
	}
}

// calendarCard 渲染带金属螺旋装订环、多层堆叠纸边和 3D 双层翻页效果的台历卡片。
// 外层保持稳定挂载以承载跟手 Pan 手势，内部通过 core.Dynamic 局部刷新翻页状态。
func calendarCard(
	cx *core.Scope,
	stateSig *core.Signal[*appState],
	deck *calendarDeck,
	onShiftMonth func(delta int, fromProgress float64),
	onSelectDay func(day time.Time),
	onOpenPicker func(),
) core.Node {
	topOrigin := core.ObjectPosition{
		X: core.PositionAxis{Offset: core.Pct(50)},
		Y: core.PositionAxis{Offset: core.Pct(0)},
	}

	// 绕顶部装订环翻折角度：0°(平躺) -> 172°(向上翻过顶部装订环)
	flipAngle := core.Interpolate(deck.flipProgress, core.Interpolation{
		Input:       []float64{0, 1},
		Output:      []float64{0, 172},
		Extrapolate: core.ExtrapolateClamp,
	})
	// 翻过 90° 后的洁白纸背：在 0.44~0.54 显现，0.80~1.0 在顶部装订环上方柔和收拢淡出
	backOpacity := core.Interpolate(deck.flipProgress, core.Interpolation{
		Input:       []float64{0, 0.44, 0.54, 0.80, 1.0},
		Output:      []float64{0, 0, 0.98, 0.92, 0},
		Extrapolate: core.ExtrapolateClamp,
	})
	// 底层纸页在顶页掀起时随光线透入逐渐消退的遮挡投影
	castShadowOpacity := core.Interpolate(deck.flipProgress, core.Interpolation{
		Input:       []float64{0, 0.15, 0.65, 1.0},
		Output:      []float64{0.18, 0.24, 0.08, 0},
		Extrapolate: core.ExtrapolateClamp,
	})

	return core.View{
		TestID: "calendar-card",
		Responder: &core.Responder{
			Claims: []core.TouchClaim{{OnPan: true}},
		},
		OnPan: func(event core.PanEvent) {
			switch event.Phase {
			case core.GestureBegan:
				deck.stopAnim()
				deck.dragging = true
				deck.dragDir = 0
				deck.lastProgress = 0
			case core.GestureChanged:
				if !deck.dragging {
					return
				}
				ty := float64(event.Translation.Y)
				tx := float64(event.Translation.X)
				if math.Abs(ty) < 6 && deck.dragDir == 0 {
					return
				}
				if deck.dragDir == 0 {
					if math.Abs(ty) <= math.Abs(tx) {
						return
					}
					if ty < 0 {
						deck.dragDir = 1
					} else {
						deck.dragDir = -1
					}
					deck.leavingMonth.Set(time.Time{})
					deck.flipDir.Set(deck.dragDir)
				}
				if deck.dragDir > 0 {
					p := clampFloat(-ty/220.0, 0, 0.88)
					deck.lastProgress = p
					deck.flipProgress.Set(p)
				} else {
					p := clampFloat(1.0-ty/220.0, 0.12, 1.0)
					deck.lastProgress = p
					deck.flipProgress.Set(p)
				}
			case core.GestureEnded, core.GestureCancelled:
				ty := float64(event.Translation.Y)
				tx := float64(event.Translation.X)
				dir := deck.dragDir
				progress := deck.lastProgress
				deck.dragging = false
				deck.dragDir = 0

				// 兼容一次性合成的 Pan 手势（例如 nsgotest.Pan）
				if dir == 0 && event.Phase == core.GestureEnded && math.Abs(ty) > 50 && math.Abs(ty) > math.Abs(tx) {
					if ty < 0 {
						onShiftMonth(1, 0)
					} else {
						onShiftMonth(-1, 1)
					}
					return
				}
				if dir == 0 {
					return
				}
				committed := false
				if event.Phase == core.GestureEnded {
					if dir > 0 && (ty < -52 || progress > 0.28) {
						committed = true
						onShiftMonth(1, progress)
					} else if dir < 0 && (ty > 52 || progress < 0.72) {
						committed = true
						onShiftMonth(-1, progress)
					}
				}
				if !committed {
					target := 0.0
					if dir < 0 {
						target = 1.0
					}
					deck.animRun = cx.StartAnimation(core.Spring(deck.flipProgress, target, core.SpringConfig{
						Stiffness: 280,
						Damping:   26,
					}), func(finished bool) {
						if finished {
							deck.flipDir.Set(0)
							deck.leavingMonth.Set(time.Time{})
							deck.flipProgress.Set(0)
						}
					})
				}
			}
		},
		Style: core.Style{
			Position: core.Relative,
			Padding:  core.Edges{Top: 8, Bottom: 9},
			Overflow: core.Visible,
		},
		Children: []core.Node{
			// 底部第 2 层堆叠纸张（最底层，营造实体厚台历感）
			core.View{
				Style: core.Style{
					Position:      core.Absolute,
					Left:          core.Pt(12),
					Right:         core.Pt(12),
					Bottom:        core.Pt(2),
					Height:        core.Pt(32),
					Background:    core.RGB(0xf4f5f7),
					CornerRadius:  20,
					BorderColor:   core.RGBA(0x000000, 0.06),
					BorderWidth:   0.6,
					PointerEvents: core.PointerEventsNone,
					Shadows: []core.BoxShadow{
						{Offset: core.Point{X: 0, Y: 6}, Blur: 18, Color: core.RGBA(0x101828, 0.07)},
					},
				},
			},
			// 底部第 1 层堆叠纸张（次底层）
			core.View{
				Style: core.Style{
					Position:      core.Absolute,
					Left:          core.Pt(6),
					Right:         core.Pt(6),
					Bottom:        core.Pt(6),
					Height:        core.Pt(32),
					Background:    core.RGB(0xfafbfc),
					CornerRadius:  21,
					BorderColor:   core.RGBA(0x000000, 0.055),
					BorderWidth:   0.6,
					PointerEvents: core.PointerEventsNone,
				},
			},
			// 3D 透视纸页容器（内部局部 Dynamic 响应月份与翻页状态）
			core.Dynamic(func(*core.Scope) core.Node {
				state := stateSig.Get()
				currentMonth := state.month()
				selected := state.selected()
				dir := deck.flipDir.Get()
				leaving := deck.leavingMonth.Get()

				var baseMonth, topMonth time.Time
				hasFlip := dir != 0
				if !hasFlip {
					topMonth = currentMonth
				} else if dir > 0 {
					if leaving.IsZero() {
						topMonth = currentMonth
						baseMonth = currentMonth.AddDate(0, 1, 0)
					} else {
						topMonth = leaving
						baseMonth = currentMonth
					}
				} else {
					if leaving.IsZero() {
						baseMonth = currentMonth
						topMonth = currentMonth.AddDate(0, -1, 0)
					} else {
						baseMonth = leaving
						topMonth = currentMonth
					}
				}

				baseIsPrimary := hasFlip && dir > 0 && !leaving.IsZero()
				topIsPrimary := !baseIsPrimary

				activeSheet := calendarPaperFace(state, topMonth, selected, topIsPrimary, onSelectDay, onOpenPicker)

				var pages []core.Node
				if hasFlip {
					// 1. 底层静态纸页（完整展示目标月）
					pages = append(pages, core.View{
						Style: core.Style{Width: core.Pct(100)},
						Children: []core.Node{
							calendarPaperFace(state, baseMonth, selected, baseIsPrimary, onSelectDay, onOpenPicker),
							// 顶部掀页投射到下层纸面的动态柔和阴影
							core.View{
								Style: core.Style{
									Position:      core.Absolute,
									Top:           core.Pt(0),
									Left:          core.Pt(0),
									Right:         core.Pt(0),
									Height:        core.Pt(110),
									CornerRadius:  22,
									PointerEvents: core.PointerEventsNone,
									Gradients: []core.Gradient{{
										Kind:  core.GradientLinear,
										Angle: 180,
										Stops: []core.ColorStop{
											{Color: core.RGBA(0x0f141e, 0.22), At: core.Pct(0)},
											{Color: core.RGBA(0x0f141e, 0.06), At: core.Pct(45)},
											{Color: core.RGBA(0x0f141e, 0.0), At: core.Pct(100)},
										},
									}},
									Animated: &core.AnimatedStyle{Opacity: castShadowOpacity},
								},
							},
						},
					})

					// 2. 顶层翻折纸页（正面，BackfaceHidden 翻过 90° 自动隐藏）
					pages = append(pages, core.View{
						Style: core.Style{
							Position:        core.Absolute,
							Top:             core.Pt(0),
							Left:            core.Pt(0),
							Right:           core.Pt(0),
							Bottom:          core.Pt(0),
							ZIndex:          3,
							TransformOrigin: topOrigin,
							BackfaceHidden:  true,
							PointerEvents:   core.PointerEventsNone,
							Animated:        &core.AnimatedStyle{RotateX: flipAngle},
						},
						Children: []core.Node{activeSheet},
					})

					// 3. 顶层翻折纸页的洁白纸背（翻过 90° 后沿同一转轴展现在铁环上方，带折痕柔光渐变）
					pages = append(pages, core.View{
						Style: core.Style{
							Position:        core.Absolute,
							Top:             core.Pt(0),
							Left:            core.Pt(0),
							Right:           core.Pt(0),
							Bottom:          core.Pt(0),
							ZIndex:          4,
							TransformOrigin: topOrigin,
							CornerRadius:    22,
							Background:      core.RGB(0xfafafa),
							BorderColor:     core.RGBA(0x000000, 0.05),
							BorderWidth:     0.5,
							PointerEvents:   core.PointerEventsNone,
							Gradients: []core.Gradient{{
								Kind:  core.GradientLinear,
								Angle: 180,
								Stops: []core.ColorStop{
									{Color: core.RGB(0xe9ebef), At: core.Pct(0)},
									{Color: core.RGB(0xf8f9fa), At: core.Pct(18)},
									{Color: core.RGB(0xffffff), At: core.Pct(55)},
									{Color: core.RGB(0xf2f3f6), At: core.Pct(92)},
									{Color: core.RGB(0xe5e7ec), At: core.Pct(100)},
								},
							}},
							Shadows: []core.BoxShadow{
								{Offset: core.Point{X: 0, Y: -6}, Blur: 18, Color: core.RGBA(0x0f1423, 0.09)},
							},
							Animated: &core.AnimatedStyle{
								RotateX: flipAngle,
								Opacity: backOpacity,
							},
						},
					})
				} else {
					pages = append(pages, activeSheet)
				}

				return core.View{
					Style: core.Style{
						Position:    core.Relative,
						Perspective: 920,
						Overflow:    core.Visible,
					},
					Children: pages,
				}
			}),
			// 顶部 11 枚金属螺旋装订环（叠放于纸页顶部打孔之上，真实穿住纸页）
			spiralBindingRings(),
		},
	}
}

// spiralBindingRings 绘制横跨台历顶边的 11 枚立体金属螺旋装订环与纸孔暗影。
func spiralBindingRings() core.Node {
	const ringCount = 11
	rings := make([]core.Node, 0, ringCount)
	for range ringCount {
		rings = append(rings, core.View{
			Style: core.Style{
				Width:          core.Pt(14),
				Height:         core.Pt(23),
				Direction:      core.Column,
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifyEnd,
				Position:       core.Relative,
			},
			Children: []core.Node{
				// 纸面上的圆形打孔洞
				core.View{
					Style: core.Style{
						Width:        core.Pt(8),
						Height:       core.Pt(8),
						CornerRadius: 4,
						Background:   core.RGB(0xced1d8),
						Gradients: []core.Gradient{{
							Kind:  core.GradientLinear,
							Angle: 180,
							Stops: []core.ColorStop{
								{Color: core.RGB(0x9ca0aa), At: core.Pct(0)},
								{Color: core.RGB(0xdce0e6), At: core.Pct(100)},
							},
						}},
					},
				},
				// 穿过纸孔向上拱起的银灰色金属螺旋柱
				core.View{
					Style: core.Style{
						Position:     core.Absolute,
						Top:          core.Pt(0),
						Width:        core.Pt(4.6),
						Height:       core.Pt(19),
						CornerRadius: 2.3,
						Background:   core.RGB(0xc8ccd3),
						BorderColor:  core.RGBA(0x000000, 0.08),
						BorderWidth:  0.4,
						Gradients: []core.Gradient{{
							Kind:  core.GradientLinear,
							Angle: 90,
							Stops: []core.ColorStop{
								{Color: core.RGB(0x9fa4ae), At: core.Pct(0)},
								{Color: core.RGB(0xfafbfc), At: core.Pct(36)},
								{Color: core.RGB(0xd2d5dc), At: core.Pct(72)},
								{Color: core.RGB(0x888d97), At: core.Pct(100)},
							},
						}},
						Shadows: []core.BoxShadow{
							{Offset: core.Point{X: 0, Y: 2}, Blur: 3, Color: core.RGBA(0x000000, 0.16)},
						},
					},
				},
			},
		})
	}
	return core.View{
		Style: core.Style{
			Position:       core.Absolute,
			Top:            core.Pt(0),
			Left:           core.Pt(22),
			Right:          core.Pt(22),
			Height:         core.Pt(23),
			ZIndex:         8,
			Direction:      core.Row,
			AlignItems:     core.AlignStart,
			JustifyContent: core.JustifySpaceBetween,
			PointerEvents:  core.PointerEventsNone,
		},
		Children: rings,
	}
}

// calendarPaperFace 渲染单张台历纸页（月份标题行、星期行、7 列严格等宽日期网格）。
func calendarPaperFace(
	state *appState,
	month, selected time.Time,
	primary bool,
	onSelectDay func(day time.Time),
	onOpenPicker func(),
) core.Node {
	weekdays := []string{"一", "二", "三", "四", "五", "六", "日"}
	leading := (int(month.Weekday()) + 6) % 7
	if state.SundayFirst {
		weekdays = []string{"日", "一", "二", "三", "四", "五", "六"}
		leading = int(month.Weekday())
	}
	weekdayNodes := make([]core.Node, 0, len(weekdays))
	for _, wd := range weekdays {
		weekdayNodes = append(weekdayNodes, core.View{
			Style: core.Style{
				FlexGrow:       1,
				FlexBasis:      core.Pt(0),
				Height:         core.Pt(22),
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifyCenter,
			},
			Children: []core.Node{
				core.Text{
					Content: wd,
					Style: core.Style{
						FontSize:   12,
						FontWeight: core.FontWeightMedium,
						Color:      mutedLight,
						TextAlign:  core.TextAlignCenter,
					},
				},
			},
		})
	}

	daysInMonth := time.Date(month.Year(), month.Month()+1, 0, 0, 0, 0, 0, month.Location()).Day()
	rows := (leading + daysInMonth + 6) / 7
	if rows < 5 {
		rows = 5
	}
	first := month.AddDate(0, 0, -leading)
	today := time.Now()

	gridRows := make([]core.Node, 0, rows)
	for week := range rows {
		cells := make([]core.Node, 0, 7)
		for col := range 7 {
			day := first.AddDate(0, 0, week*7+col)
			inside := day.Month() == month.Month()
			if !inside && state.HideAdjacent {
				cells = append(cells, core.View{Style: core.Style{FlexGrow: 1, FlexBasis: core.Pt(0), Height: core.Pt(46)}})
				continue
			}
			isSelected := sameDay(day, selected)
			isToday := sameDay(day, today)
			summary, hasItems := state.daySummaryOn(day)
			cells = append(cells, calendarDayCell(state, day, inside, isSelected, isToday, summary, hasItems, primary, onSelectDay))
		}
		gridRows = append(gridRows, core.View{
			Style:    core.Style{Direction: core.Row, Gap: 2},
			Children: cells,
		})
	}

	monthTitleID := ""
	if primary {
		monthTitleID = "month-title"
	}

	return core.View{
		Style: core.Style{
			Direction:    core.Column,
			Gap:          4,
			Padding:      core.Edges{Top: 18, Right: 14, Bottom: 13, Left: 14},
			Background:   paper,
			CornerRadius: 22,
			BorderColor:  core.RGBA(0x000000, 0.06),
			BorderWidth:  0.6,
			Shadows: []core.BoxShadow{
				{Offset: core.Point{X: 0, Y: 10}, Blur: 26, Color: core.RGBA(0x0f172a, 0.075)},
				{Offset: core.Point{X: 0, Y: 2}, Blur: 6, Color: core.RGBA(0x0f172a, 0.035)},
			},
		},
		Children: []core.Node{
			// 卡片内月份页眉：左「12月 2026」（点按可跳转年月）
			core.View{
				Style: core.Style{
					Direction:  core.Row,
					AlignItems: core.AlignCenter,
					Height:     core.Pt(36),
					Padding:    core.Symmetric(0, 4),
				},
				Children: []core.Node{
					core.View{
						OnPress: func(core.PressEvent) { onOpenPicker() },
						Style: core.Style{
							FlexGrow:       1,
							Direction:      core.Row,
							AlignItems:     core.AlignCenter,
							JustifyContent: core.JustifyStart,
							Height:         core.Pt(36),
						},
						Children: []core.Node{
							core.Text{
								TestID: monthTitleID,
								Style: core.Style{
									FontSize:      20,
									LetterSpacing: -0.4,
								},
								Spans: []core.Span{
									{
										Content: fmt.Sprintf("%d月", month.Month()),
										Style: core.Style{
											FontWeight: core.FontWeightBold,
											Color:      ink,
										},
									},
									{
										Content: fmt.Sprintf(" %d", month.Year()),
										Style: core.Style{
											FontWeight: core.FontWeightMedium,
											Color:      mutedLight,
										},
									},
								},
							},
						},
					},
				},
			},
			// 星期表头
			core.View{
				Style:    core.Style{Direction: core.Row, Gap: 2, Padding: core.Edges{Bottom: 2}},
				Children: weekdayNodes,
			},
			// 日期网格
			core.View{
				Style:    core.Style{Direction: core.Column, Gap: 2},
				Children: gridRows,
			},
		},
	}
}

func monthChevronButton(labelText string, svg *core.SVG, onPress func()) core.Node {
	return base.Button{
		Label:   labelText,
		OnPress: func(core.PressEvent) { onPress() },
		Style: core.Style{
			Width:          core.Pt(32),
			Height:         core.Pt(32),
			CornerRadius:   16,
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
			Pressed: &core.Style{
				Background: core.RGB(0xf0f1f4),
				Transform:  core.Transform{Scale: 0.94},
			},
		},
		Children: []core.Node{
			iconNode(svg, 17, core.RGB(0x6c6f78)),
		},
	}
}

func calendarDayCell(
	state *appState,
	day time.Time,
	inside, isSelected, isToday bool,
	summary daySummary,
	hasItems bool,
	primary bool,
	onSelectDay func(day time.Time),
) core.Node {
	dayValue := day
	key := dayKey(day)
	testID := ""
	badgeTestID := ""
	if primary {
		testID = fmt.Sprintf("day-%s", key)
		badgeTestID = fmt.Sprintf("badge-%s", key)
	}

	holidayBadge := ""
	if inside {
		holidayBadge = state.HolidayBadgeByDay[key]
	}

	// 有待办事项的本月日期：立体微倾角图标方牌 + 右下角日期/完成胶囊 + 右上角休/班微标
	if inside && hasItems {
		topHex, bottomHex := categoryGradient(summary.PrimaryCategory)
		tileOpacity := core.Alpha(1.0)
		if summary.AllDone {
			tileOpacity = core.Alpha(0.80)
		}
		badgeBg := paper
		badgeFg := ink
		badgeBorder := core.RGBA(0x000000, 0.06)
		if isSelected {
			badgeBg = ink
			badgeFg = paper
			badgeBorder = ink
		}
		badgeChildren := make([]core.Node, 0, 2)
		if summary.AllDone {
			badgeChildren = append(badgeChildren, iconNode(svgCheck, 7.5, doneGreen))
		}
		badgeChildren = append(badgeChildren, core.Text{
			Content: fmt.Sprint(day.Day()),
			Style: core.Style{
				FontSize:    9.5,
				FontWeight:  core.FontWeightBold,
				Color:       badgeFg,
				FontVariant: core.FontTabularNums,
			},
		})

		tileChildren := []core.Node{
			// 立体彩色圆角图标方牌（带微倾角和柔和阴影）
			core.View{
				Style: core.Style{
					Width:          core.Pt(32),
					Height:         core.Pt(32),
					CornerRadius:   9.5,
					AlignItems:     core.AlignCenter,
					JustifyContent: core.JustifyCenter,
					Background:     core.RGB(bottomHex),
					Opacity:        tileOpacity,
					Transform:      core.Transform{Rotate: tileTilt(day.Day())},
					Gradients: []core.Gradient{{
						Kind:  core.GradientLinear,
						Angle: 155,
						Stops: []core.ColorStop{
							{Color: core.RGB(topHex), At: core.Pct(0)},
							{Color: core.RGB(bottomHex), At: core.Pct(100)},
						},
					}},
					Shadows: []core.BoxShadow{
						{Offset: core.Point{X: 0, Y: 3}, Blur: 7, Color: core.RGBA(bottomHex, 0.28)},
					},
				},
				Children: []core.Node{
					iconNode(categorySVG(summary.PrimaryCategory), 16, paper),
				},
			},
			// 右下角悬浮小胶囊角标（展示日期数字；全部完成时附绿色对勾；选中态纯黑底白字）
			core.View{
				Style: core.Style{
					Position:       core.Absolute,
					Right:          core.Pt(1),
					Bottom:         core.Pt(1),
					Direction:      core.Row,
					AlignItems:     core.AlignCenter,
					JustifyContent: core.JustifyCenter,
					Gap:            1.5,
					MinWidth:       core.Pt(16),
					Height:         core.Pt(14.5),
					Padding:        core.Symmetric(0, 3.5),
					Background:     badgeBg,
					CornerRadius:   7.25,
					BorderColor:    badgeBorder,
					BorderWidth:    0.5,
					Shadows: []core.BoxShadow{
						{Offset: core.Point{X: 0, Y: 1.5}, Blur: 4, Color: core.RGBA(0x000000, 0.14)},
					},
				},
				Children: badgeChildren,
			},
		}
		if holidayBadge != "" {
			tileChildren = append(tileChildren, holidayBadgeNode(holidayBadge, badgeTestID, true))
		}

		return core.View{
			TestID:  testID,
			OnPress: func(core.PressEvent) { onSelectDay(dayValue) },
			Style: core.Style{
				FlexGrow:       1,
				FlexBasis:      core.Pt(0),
				Height:         core.Pt(46),
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifyCenter,
				Position:       core.Relative,
				Pressed:        &core.Style{Transform: core.Transform{Scale: 0.93}},
			},
			Children: tileChildren,
		}
	}

	// 普通日期 / 今天 / 选中日期（无事项）：方案 A 右上角「休 / 班」微标 + 独立副文本槽
	isWeekend := day.Weekday() == time.Saturday || day.Weekday() == time.Sunday
	numColor := ink
	numWeight := core.FontWeightMedium
	var cellBg core.Color
	var cellBorder core.Color
	var cellBorderW core.Points
	hasCellDecor := false

	if !inside {
		numColor = core.RGB(0x9a9faa)
	} else {
		if holidayBadge == "休" {
			cellBg = core.RGBA(0x20b46c, 0.065)
			hasCellDecor = true
		} else if holidayBadge == "班" {
			cellBg = core.RGBA(0xd93848, 0.045)
			cellBorder = core.RGBA(0xd93848, 0.18)
			cellBorderW = 0.6
			numWeight = core.FontWeightSemibold
			hasCellDecor = true
		} else if isWeekend {
			switch state.Weekend {
			case "blue":
				numColor = accent
			case "normal":
				numColor = ink
			default:
				numColor = core.RGB(0x555b66)
			}
		}

		if isSelected && !isToday {
			cellBg = core.RGB(0xf0f2f7)
			cellBorder = ink
			cellBorderW = 1.4
			numColor = ink
			numWeight = core.FontWeightBold
			hasCellDecor = true
		}
	}

	subText, subColor, subBold := cellSubLabel(state, day, inside)
	subWeight := core.FontWeightMedium
	if subBold {
		subWeight = core.FontWeightSemibold
	}

	var dayNumberNode core.Node
	if inside && isToday {
		dayNumberNode = core.View{
			Style: core.Style{
				Width:          core.Pt(26),
				Height:         core.Pt(26),
				CornerRadius:   13,
				Background:     ink,
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifyCenter,
			},
			Children: []core.Node{
				core.Text{
					Content: fmt.Sprint(day.Day()),
					Style: core.Style{
						FontSize:    14,
						FontWeight:  core.FontWeightSemibold,
						Color:       paper,
						FontVariant: core.FontTabularNums,
					},
				},
			},
		}
	} else {
		dayNumberNode = core.Text{
			Content: fmt.Sprint(day.Day()),
			Style: core.Style{
				FontSize:    15,
				FontWeight:  numWeight,
				Color:       numColor,
				FontVariant: core.FontTabularNums,
			},
		}
	}

	// 固定日期数字槽高度，避免今天（26pt 实心圆）与普通数字行高不同导致下方副标签错位。
	bodyChildren := []core.Node{
		core.View{
			Style: core.Style{
				Height:         core.Pt(26),
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifyCenter,
			},
			Children: []core.Node{dayNumberNode},
		},
	}
	if inside && subText != "" {
		bodyChildren = append(bodyChildren, core.Text{
			Content:  subText,
			MaxLines: 1,
			Style: core.Style{
				FontSize:   8.5,
				FontWeight: subWeight,
				Color:      subColor,
				TextAlign:  core.TextAlignCenter,
			},
		})
	} else if inside && isToday {
		bodyChildren = append(bodyChildren, core.Text{
			Content:  "今天",
			MaxLines: 1,
			Style: core.Style{
				FontSize:   8.5,
				FontWeight: core.FontWeightSemibold,
				Color:      ink,
				TextAlign:  core.TextAlignCenter,
			},
		})
	}

	cellChildren := make([]core.Node, 0, 3)
	// 底色与描边放进绝对定位装饰层，避免 BorderWidth 参与 Flex 列宽计算导致 7 列不等宽
	if hasCellDecor {
		cellChildren = append(cellChildren, core.View{
			Style: core.Style{
				Position:      core.Absolute,
				Top:           core.Pt(0),
				Right:         core.Pt(0),
				Bottom:        core.Pt(0),
				Left:          core.Pt(0),
				CornerRadius:  9,
				Background:    cellBg,
				BorderColor:   cellBorder,
				BorderWidth:   cellBorderW,
				PointerEvents: core.PointerEventsNone,
			},
		})
	}
	cellChildren = append(cellChildren, core.View{
		Style: core.Style{
			Direction:      core.Column,
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
			Gap:            1,
		},
		Children: bodyChildren,
	})
	if holidayBadge != "" {
		cellChildren = append(cellChildren, holidayBadgeNode(holidayBadge, badgeTestID, isToday))
	}

	return core.View{
		TestID:  testID,
		OnPress: func(core.PressEvent) { onSelectDay(dayValue) },
		Style: core.Style{
			FlexGrow:       1,
			FlexBasis:      core.Pt(0),
			Height:         core.Pt(46),
			CornerRadius:   9,
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
			Position:       core.Relative,
			Pressed:        &core.Style{Transform: core.Transform{Scale: 0.92}},
		},
		Children: cellChildren,
	}
}

// holidayBadgeNode 渲染方案 A 右上角「休 / 班」圆角微标。
// floating 为 true 时（叠放在待办方牌或今日实心圆角上）使用不透明底色与纸白描边防止透色。
func holidayBadgeNode(badge, testID string, floating bool) core.Node {
	bg := core.RGBA(0x20b46c, 0.16)
	fg := doneGreen
	if badge == "班" {
		bg = core.RGBA(0xd93848, 0.14)
		fg = dangerRed
	}
	var border core.Color
	var borderW core.Points
	var shadows []core.BoxShadow
	size := core.Pt(13.5)
	radius := core.Points(4)
	offset := core.Pt(1.5)
	if floating {
		if badge == "班" {
			bg = core.RGB(0xfdecee)
		} else {
			bg = core.RGB(0xe9f8f0)
		}
		border = paper
		borderW = 1
		size = core.Pt(14)
		radius = 4.5
		offset = core.Pt(1)
		shadows = []core.BoxShadow{
			{Offset: core.Point{X: 0, Y: 1}, Blur: 3, Color: core.RGBA(0x000000, 0.12)},
		}
	}
	return core.View{
		Style: core.Style{
			Position:       core.Absolute,
			Top:            offset,
			Right:          offset,
			ZIndex:         2,
			Width:          size,
			Height:         size,
			CornerRadius:   radius,
			Background:     bg,
			BorderColor:    border,
			BorderWidth:    borderW,
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
			PointerEvents:  core.PointerEventsNone,
			Shadows:        shadows,
		},
		Children: []core.Node{
			core.Text{
				TestID:  testID,
				Content: badge,
				Style: core.Style{
					FontSize:   8.5,
					FontWeight: core.FontWeightBold,
					Color:      fg,
					TextAlign:  core.TextAlignCenter,
				},
			},
		},
	}
}

func cellSubLabel(state *appState, day time.Time, inside bool) (string, core.Color, bool) {
	if !inside {
		return "", mutedLight, false
	}
	key := dayKey(day)
	if state.ShowFestival {
		if festival := state.FestivalByDay[key]; festival != "" {
			return festival, doneGreen, true
		}
	}
	if !state.ShowLunar {
		return "", mutedLight, false
	}
	if term := state.HolidayByDay[key]; term != "" {
		return term, accent, false
	}
	if lunar := state.LunarByDay[key]; lunar != "" {
		return lunar, muted, false
	}
	return "", mutedLight, false
}

func clampFloat(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
