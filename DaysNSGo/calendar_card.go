package main

import (
	"fmt"
	"math"
	"time"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
)

// progress 从平铺 (0) 到卷过装订环 (1)，下拉时沿同一路径反向播放。
type calendarDeck struct {
	progress *core.AnimatedValue
	flip     *core.Signal[calendarFlip]
	dragDir  int
	run      *core.AnimationRun
}

type calendarFlip struct {
	from time.Time
	dir  int
}

func newCalendarDeck(cx *core.Scope) *calendarDeck {
	return &calendarDeck{
		progress: core.NewAnimatedValue(cx, 0),
		flip:     core.NewSignal(cx, calendarFlip{}),
	}
}

func (d *calendarDeck) stop() {
	if d.run != nil {
		d.run.Stop()
		d.run = nil
	}
}

func (d *calendarDeck) settle(cx *core.Scope, target, velocity float64) {
	d.run = cx.StartAnimation(core.Spring(d.progress, target, core.SpringConfig{
		Stiffness: 220,
		Damping:   26,
		Velocity:  velocity,
	}), func(finished bool) {
		if finished {
			d.flip.Set(calendarFlip{})
		}
	})
}

func (d *calendarDeck) startFlip(cx *core.Scope, from time.Time, dir int, progress, velocity float64) {
	d.stop()
	cx.PlayHaptic(core.HapticLight)
	if cx.Env().ReduceMotion() {
		d.flip.Set(calendarFlip{})
		return
	}
	_, target := calendarFlipEnds(dir)
	d.progress.Set(progress)
	d.flip.Set(calendarFlip{from: from, dir: dir})
	d.settle(cx, target, velocity)
}

func calendarFlipEnds(dir int) (rest, target float64) {
	if dir < 0 {
		return 1, 0
	}
	return 0, 1
}

func (d *calendarDeck) pan(cx *core.Scope, month time.Time, event core.PanEvent, shift func(int, float64, float64)) {
	y, x := float64(event.Translation.Y), float64(event.Translation.X)
	if event.Phase == core.GestureBegan {
		d.dragDir = 0
		return
	}
	if event.Phase != core.GestureChanged && event.Phase != core.GestureEnded && event.Phase != core.GestureCancelled {
		return
	}
	if d.dragDir == 0 {
		if event.Phase == core.GestureCancelled || math.Abs(y) < 6 || math.Abs(y) <= math.Abs(x) {
			return
		}
		d.dragDir = 1
		if y > 0 {
			d.dragDir = -1
		}
		if event.Phase == core.GestureChanged && !cx.Env().ReduceMotion() {
			d.stop()
			d.flip.Set(calendarFlip{from: month, dir: d.dragDir})
		}
	}

	dir := d.dragDir
	rest, target := calendarFlipEnds(dir)
	distance := max(0, -y*float64(dir))
	// 拉得越远，阻力越大；始终留一段行程给松手后的回弹。
	const dragRange = 108.0
	progress := rest + (target-rest)*0.90*distance/(distance+dragRange)
	if event.Phase == core.GestureChanged {
		if !cx.Env().ReduceMotion() {
			d.progress.Set(progress)
		}
		return
	}

	d.dragDir = 0
	forwardSpeed := -float64(event.Velocity.Y) * float64(dir)
	velocity := (target - rest) * 0.90 * dragRange * forwardSpeed / math.Pow(distance+dragRange, 2)
	if !cx.Env().ReduceMotion() && d.flip.Get() == (calendarFlip{from: month, dir: dir}) {
		// 系统取消时，保留最后一次拖动的位置再回弹。
		if event.Phase == core.GestureEnded {
			d.progress.Set(progress)
		}
		// 若宿主未能提交新月份，预览页仍能自行回到原位。
		d.settle(cx, rest, 0)
	}
	const commitDistance = 52.0
	if event.Phase == core.GestureEnded && (distance >= commitDistance || (distance >= 18 && forwardSpeed >= 520)) {
		shift(dir, progress, clampFloat(velocity, -3, 3))
	}
}

// 外层稳定承载手势；卷动期间只渲染两个月份，每周的内容只绘制一次。
func calendarCard(
	cx *core.Scope,
	stateSig *core.Signal[*appState],
	deck *calendarDeck,
	onShiftMonth func(delta int, progress, velocity float64),
	onSelectDay func(day time.Time),
	onOpenPicker func(),
) core.Node {
	return core.View{
		TestID: "calendar-card",
		Responder: &core.Responder{
			Claims: []core.TouchClaim{{OnPan: true}},
		},
		OnPan: func(event core.PanEvent) {
			deck.pan(cx, stateSig.Get().month(), event, onShiftMonth)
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
			core.Dynamic(func(*core.Scope) core.Node {
				state := stateSig.Get()
				month := state.month()
				flip := deck.flip.Get()
				face := func(m time.Time, motion *calendarDeck) core.Node {
					return calendarPaperFace(state, m, state.selected(), sameMonth(m, month), motion, onSelectDay, onOpenPicker)
				}
				_, rows := calendarWeeks(state, month)
				if flip.dir != 0 && !cx.Env().ReduceMotion() {
					top, base := flip.from, flip.from.AddDate(0, flip.dir, 0)
					if flip.dir < 0 {
						top, base = base, top
					}
					if sameMonth(month, top) || sameMonth(month, base) {
						return calendarPaperSurface(rows, face(base, nil), face(top, deck))
					}
				}
				return calendarPaperSurface(rows, face(month, nil))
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

const (
	calendarRowHeight = 46
	calendarRowGap    = 2
	calendarHeader    = 18 + 36 + 4
	calendarWeekdays  = 22 + 2 + 4
	calendarFooter    = 13
	calendarInset     = 14
	calendarRadius    = 22
	calendarBorder    = 0.6
)

func calendarWeeks(state *appState, month time.Time) (leading, rows int) {
	leading = (int(month.Weekday()) + 6) % 7
	if state.SundayFirst {
		leading = int(month.Weekday())
	}
	days := time.Date(month.Year(), month.Month()+1, 0, 0, 0, 0, 0, month.Location()).Day()
	return leading, max(5, (leading+days+6)/7)
}

func calendarPaperHeight(rows int) core.Points {
	return calendarHeader + calendarWeekdays + core.Points(rows*(calendarRowHeight+calendarRowGap)-calendarRowGap) + calendarFooter
}

// 底纸固定铺满当前卡片，独立裁切日期内容；五周和六周切换时也不会露出纸堆间的底色。
func calendarPaperSurface(rows int, children ...core.Node) core.Node {
	return core.View{
		Style: core.Style{
			Height:       core.Pt(calendarPaperHeight(rows) + 2*calendarBorder),
			Background:   paper,
			CornerRadius: calendarRadius,
			BorderColor:  core.RGBA(0x000000, 0.06),
			BorderWidth:  calendarBorder,
			Shadows: []core.BoxShadow{
				{Offset: core.Point{Y: 10}, Blur: 26, Color: core.RGBA(0x0f172a, 0.075)},
				{Offset: core.Point{Y: 2}, Blur: 6, Color: core.RGBA(0x0f172a, 0.035)},
			},
		},
		Children: []core.Node{core.View{
			Style: core.Style{
				Position:     core.Relative,
				FlexGrow:     1,
				CornerRadius: calendarRadius - calendarBorder,
				Overflow:     core.Hidden,
			},
			Children: children,
		}},
	}
}

// calendarClothFace 将页眉和各周横带投影到同一平面，相邻带共用边界。
// 只预采样折叠轨迹；逐帧插值、变换和明暗都由平台的动画图负责。
func calendarClothFace(d *calendarDeck, header, weekdays core.Node, rows []core.Node) core.Node {
	const samples = 49
	var input, edge, edgeShade [samples]float64
	for i := range input {
		input[i] = float64(i) / (samples - 1)
	}
	track := func(values []float64) core.AnimatedNode {
		return core.Interpolate(d.progress, core.Interpolation{
			Input: input[:], Output: values, Extrapolate: core.ExtrapolateClamp,
		})
	}
	height := float64(calendarPaperHeight(len(rows)))
	// 自由边先卷起，褶皱再向上移。
	angleAt := func(progress, position float64) float64 {
		t := clampFloat((1.55*progress+position-0.93)/0.58, 0, 1)
		return (2.05 + 0.52*position) * t * t * (3 - 2*t)
	}
	shadeAt := func(cos float64) float64 {
		return 0.10*(1-cos) + 0.18*(1-cos*cos)
	}
	for i, p := range input {
		edgeShade[i] = shadeAt(math.Cos(angleAt(p, 0)))
	}
	light := func(opacity core.AnimatedNode, colorAtTop bool) core.Node {
		top, bottom := core.RGB(0x8994a9), core.RGBA(0x8994a9, 0)
		if !colorAtTop {
			top, bottom = bottom, top
		}
		return core.View{Style: core.Style{
			Position: core.Absolute, Top: core.Pt(0), Left: core.Pt(0), Right: core.Pt(0), Bottom: core.Pt(0),
			Gradients: []core.Gradient{{Kind: core.GradientLinear, Angle: 180, Stops: []core.ColorStop{
				{Color: top, At: core.Pct(0)}, {Color: bottom, At: core.Pct(100)},
			}}},
			Animated: &core.AnimatedStyle{Opacity: opacity},
		}}
	}
	var y float64
	bands := make([]core.Node, 0, len(rows)+2)
	add := func(h float64, padTop core.Points, content core.Node) {
		var scales, offsets, inkOpacity, topShade, bottomShade [samples]float64
		last := y+h >= height
		for i, p := range input {
			cos := math.Cos(angleAt(p, (y+h/2)/height))
			start, end := edge[i], edge[i]+h*cos
			edge[i] = end
			// 投影后再让内边搭接 1pt，避免像素取整和抗锯齿漏出下层日期。
			bleed := min(1, (1-math.Abs(cos))*8)
			low, high := min(start, end), max(start, end)
			if (cos >= 0 && y > 0) || (cos < 0 && !last) {
				low -= bleed
			}
			if (cos >= 0 && !last) || (cos < 0 && y > 0) {
				high += bleed
			}
			scales[i] = (high - low) / h
			offsets[i] = (low+high-h)/2 - y
			inkOpacity[i] = clampFloat(cos*8, 0, 1)
			shade := shadeAt(math.Cos(angleAt(p, (y+h)/height)))
			topShade[i], bottomShade[i] = edgeShade[i], shade
			if cos < 0 {
				topShade[i], bottomShade[i] = shade, edgeShade[i]
			}
			edgeShade[i] = shade
		}
		bands = append(bands, core.View{
			Style: core.Style{
				Position: core.Absolute, Top: core.Pt(core.Points(y)), Left: core.Pt(0), Right: core.Pt(0), Height: core.Pt(core.Points(h)),
				// 圆角只由整张纸面的剪裁提供，横带本身必须铺到两侧。
				Overflow:   core.Hidden,
				Background: paper,
				Animated:   &core.AnimatedStyle{TranslateY: track(offsets[:]), ScaleY: track(scales[:])},
			},
			Children: []core.Node{
				core.View{
					Style: core.Style{
						Position: core.Absolute, Top: core.Pt(0), Left: core.Pt(0), Right: core.Pt(0), Bottom: core.Pt(0),
						Padding:  core.Edges{Top: padTop, Left: calendarInset, Right: calendarInset},
						Animated: &core.AnimatedStyle{Opacity: track(inkOpacity[:])},
					},
					Children: []core.Node{content},
				},
				light(track(topShade[:]), true),
				light(track(bottomShade[:]), false),
			},
		})
		y += h
	}
	add(calendarHeader, 18, header)
	add(calendarWeekdays, 0, weekdays)
	for i, row := range rows {
		if i == len(rows)-1 {
			add(calendarRowHeight+calendarFooter, 0, row)
		} else {
			add(calendarRowHeight+calendarRowGap, 0, row)
		}
	}
	return core.View{
		Style: core.Style{
			Position: core.Absolute, Top: core.Pt(0), Left: core.Pt(0), Right: core.Pt(0), Height: core.Pt(core.Points(height)),
			ZIndex: 3, PointerEvents: core.PointerEventsNone,
			Animated: &core.AnimatedStyle{Opacity: core.Interpolate(d.progress, core.Interpolation{
				Input: []float64{0, 0.57, 0.91, 1}, Output: []float64{1, 1, 0, 0}, Extrapolate: core.ExtrapolateClamp,
			})},
		},
		Children: bands,
	}
}

// calendarPaperFace 渲染单张台历纸页（月份标题行、星期行、7 列严格等宽日期网格）。
func calendarPaperFace(
	state *appState,
	month, selected time.Time,
	primary bool,
	motion *calendarDeck,
	onSelectDay func(day time.Time),
	onOpenPicker func(),
) core.Node {
	weekdays := []string{"一", "二", "三", "四", "五", "六", "日"}
	if state.SundayFirst {
		weekdays = []string{"日", "一", "二", "三", "四", "五", "六"}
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

	leading, rows := calendarWeeks(state, month)
	first := month.AddDate(0, 0, -leading)
	today := time.Now()

	gridRows := make([]core.Node, 0, rows)
	for week := range rows {
		cells := make([]core.Node, 0, 7)
		for col := range 7 {
			day := first.AddDate(0, 0, week*7+col)
			inside := day.Month() == month.Month()
			if !inside && state.HideAdjacent {
				cells = append(cells, core.View{Style: core.Style{FlexGrow: 1, FlexBasis: core.Pt(0), Height: core.Pt(calendarRowHeight)}})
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

	header := core.View{
		Style: core.Style{
			Direction:  core.Row,
			AlignItems: core.AlignCenter,
			Height:     core.Pt(36),
			Padding:    core.Symmetric(0, 4),
		},
		Children: []core.Node{core.View{
			OnPress: func(core.PressEvent) { onOpenPicker() },
			Style: core.Style{
				FlexGrow:   1,
				Direction:  core.Row,
				AlignItems: core.AlignCenter,
				Height:     core.Pt(36),
			},
			Children: []core.Node{core.Text{
				TestID: monthTitleID,
				Style:  core.Style{FontSize: 20, LetterSpacing: -0.4},
				Spans: []core.Span{
					{Content: fmt.Sprintf("%d月", month.Month()), Style: core.Style{FontWeight: core.FontWeightBold, Color: ink}},
					{Content: fmt.Sprintf(" %d", month.Year()), Style: core.Style{FontWeight: core.FontWeightMedium, Color: mutedLight}},
				},
			}},
		}},
	}
	weekdayRow := core.View{
		Style:    core.Style{Direction: core.Row, Gap: 2, Padding: core.Edges{Bottom: 2}},
		Children: weekdayNodes,
	}
	if motion != nil {
		return calendarClothFace(motion, header, weekdayRow, gridRows)
	}

	style := core.Style{
		Direction:  core.Column,
		Gap:        4,
		FlexShrink: core.NoShrink,
		Padding:    core.Edges{Top: 18, Right: calendarInset, Bottom: calendarFooter, Left: calendarInset},
	}
	if !primary {
		style.PointerEvents = core.PointerEventsNone
	}
	return core.View{
		Style: style,
		Children: []core.Node{header, weekdayRow, core.View{
			Style:    core.Style{Direction: core.Column, Gap: calendarRowGap},
			Children: gridRows,
		}},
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
				Height:         core.Pt(calendarRowHeight),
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
			Height:         core.Pt(calendarRowHeight),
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
