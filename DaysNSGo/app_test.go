package main

import (
	"encoding/json"
	"math"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestMain(m *testing.M) { nsgotest.Main(m) }

func TestMonthNavigationUsesHostState(t *testing.T) {
	month := time.Date(2026, time.December, 1, 0, 0, 0, 0, time.Local)
	host := testHost(t, &appState{Month: float64(month.Unix()), SelectedDay: float64(month.Unix()), LunarByDay: map[string]string{}, HolidayByDay: map[string]string{}})
	app := nsgotest.Start(t, Root, nsgotest.Host(host))
	if got := app.Find("id:month-title").Text; got != "12月 2026" {
		t.Fatalf("initial month title = %q", got)
	}

	app.Pan("id:calendar-card", core.Point{Y: -120})
	app.Advance(time.Second)
	if got := app.Find("id:month-title").Text; got != "1月 2027" {
		t.Fatalf("after next month title = %q, want 1月 2027", got)
	}

	app.Pan("id:calendar-card", core.Point{Y: 120})
	app.Advance(time.Second)
	if got := app.Find("id:month-title").Text; got != "12月 2026" {
		t.Fatalf("after prev month title = %q, want 12月 2026", got)
	}
}

func TestCalendarSwipeWithReducedMotion(t *testing.T) {
	month := time.Date(2026, time.December, 1, 0, 0, 0, 0, time.Local)
	host := testHost(t, &appState{Month: float64(month.Unix()), SelectedDay: float64(month.Unix())})
	app := nsgotest.Start(t, Root, nsgotest.Host(host), nsgotest.ManualFrames(), nsgotest.Environment(core.Environment{ReduceMotion: true}))
	app.Pan("id:calendar-card", core.Point{Y: -25}, core.Point{Y: -120})
	if got := app.Find("id:month-title").Text; got != "1月 2027" {
		t.Fatalf("after upward swipe title = %q, want 1月 2027", got)
	}
	if app.Exists("id:day-2026-12-01") {
		t.Fatal("previous month remains after switching with reduced motion")
	}
}

func TestCalendarUncommittedSwipesKeepMonth(t *testing.T) {
	month := time.Date(2027, time.April, 1, 0, 0, 0, 0, time.Local)
	state := &appState{Month: float64(month.Unix()), SelectedDay: float64(month.Unix())}
	app := nsgotest.Start(t, Root, nsgotest.Host(testHost(t, state)), nsgotest.ManualFrames())
	const card = "id:calendar-card"
	initialHeight := app.Find(card).Bounds().Size.Height
	checkMonth := func(stage string) {
		t.Helper()
		if got := app.Find("id:month-title").Text; got != "4月 2027" {
			t.Fatalf("%s: month title = %q, want 4月 2027", stage, got)
		}
		if got := app.Find(card).Bounds().Size.Height; got != initialHeight {
			t.Fatalf("%s: card height = %v, want %v", stage, got, initialHeight)
		}
	}

	app.Pan(card, core.Point{X: 82, Y: -55}, core.Point{X: 125, Y: -75})
	checkMonth("horizontal swipe")
	app.Pan(card, core.Point{Y: -9}, core.Point{Y: -15})
	app.Advance(time.Second)
	checkMonth("short swipe")

	finger := app.Touch(card, core.Point{X: 185, Y: 215})
	finger.Move(core.Point{X: 185, Y: 185})
	finger.Move(core.Point{X: 185, Y: 105})
	checkMonth("drag towards the taller next month")
	finger.Cancel()
	app.Advance(time.Second)
	checkMonth("cancelled swipe")

	app.Pan(card, core.Point{Y: 105}, core.Point{Y: 8})
	app.Advance(time.Second)
	checkMonth("reversed swipe")
	app.Press("id:day-2027-04-15")
	if got, want := state.selected(), month.AddDate(0, 0, 14); !sameDay(got, want) {
		t.Fatalf("after cancelled flips selected day = %v, want %v", got, want)
	}
}

func TestCalendarFoldDoesNotExposeBackingBetweenBands(t *testing.T) {
	if nsgotest.Target() != "ios_simulator" && nsgotest.Target() != "ios" {
		t.Skip("checks composited UIKit pixels")
	}

	var ratio float64
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		ratio = float64(cx.Env().PixelRatio())
		deck := newCalendarDeck(cx)
		rows := []core.Node{core.View{}, core.View{}, core.View{}, core.View{}, core.View{}, core.View{}}
		return core.View{
			Style: core.Style{Padding: core.All(20)},
			Children: []core.Node{
				core.View{
					TestID: "fold-stage",
					Style: core.Style{
						Position: core.Relative, Height: core.Pt(calendarPaperHeight(len(rows))),
						Overflow: core.Hidden, Background: core.RGB(0xff0000),
					},
					Children: []core.Node{calendarClothFace(deck, core.View{}, core.View{}, rows)},
				},
				core.Text{TestID: "pull", Content: "Pull", OnPress: func(core.PressEvent) { deck.progress.Set(0.35) }},
				core.Text{TestID: "roll", Content: "Roll", OnPress: func(core.PressEvent) { deck.progress.Set(0.55) }},
			},
		}
	})
	bounds := app.Find("id:fold-stage").Bounds()
	pixel := func(pt core.Points) int { return int(math.Round(float64(pt) * ratio)) }
	left, right := pixel(bounds.Origin.X), pixel(bounds.Origin.X+bounds.Size.Width)
	top, bottom := pixel(bounds.Origin.Y), pixel(bounds.Origin.Y+bounds.Size.Height)
	for _, phase := range []string{"pull", "roll"} {
		app.Press("id:" + phase)
		img := app.Capture()
		for _, x := range []int{left + pixel(3), (left + right) / 2, right - pixel(3)} {
			firstCloth, lastCloth, firstGap := -1, -1, -1
			for y := top + 1; y < bottom-1; y++ {
				r, g, _, _ := img.At(x, y).RGBA()
				if r > g+8192 {
					if firstCloth != -1 && firstGap == -1 {
						firstGap = y
					}
				} else {
					if firstCloth == -1 {
						firstCloth = y
					}
					lastCloth = y
				}
			}
			if lastCloth-firstCloth < pixel(40) || firstGap == -1 {
				t.Fatalf("%s at x=%d: expected the fold to show cloth and reveal part of the backing", phase, x-left)
			}
			if firstGap < lastCloth {
				t.Fatalf("%s at x=%d: backing leaked at row %d before the fold edge at %d", phase, x-left, firstGap-top, lastCloth-top)
			}
		}
	}
}

func TestScopePillSwitchesBetweenMonthAndDayView(t *testing.T) {
	month := time.Date(2026, time.December, 1, 0, 0, 0, 0, time.Local)
	items := []task{
		{ID: "task-1", Title: "晨会", Date: float64(month.Add(9 * time.Hour).Unix()), Category: "work"},
		{ID: "task-2", Title: "健身", Date: float64(month.AddDate(0, 0, 5).Add(18 * time.Hour).Unix()), Category: "sport", Done: true},
	}
	host := testHost(t, &appState{Items: items, Month: float64(month.Unix()), SelectedDay: float64(month.Unix()), LunarByDay: map[string]string{}, HolidayByDay: map[string]string{}})
	app := nsgotest.Start(t, Root, nsgotest.Host(host))

	// 默认本月视图可同时看到本月不同日期的待办，顶部计数显示未完成数 1
	if got := app.Find("id:hero-pending-count").Text; got != "1" {
		t.Fatalf("hero pending count = %q, want 1", got)
	}
	if app.Find("id:task-task-2") == nil {
		t.Fatal("month scope should display all tasks in the displayed month")
	}

	// 点击胶囊切到当日视图（12月1日），只展示当天任务
	app.Press("id:scope-pill")
	app.Settle()
	if app.Find("id:task-task-1") == nil {
		t.Fatal("day scope should keep selected day task")
	}
	if len(app.Query("id:task-task-2")) != 0 {
		t.Fatal("day scope should hide tasks on other days")
	}

	// 点击日历 6 日切换到 6 日任务
	app.Press("id:day-2026-12-06")
	app.Settle()
	if app.Find("id:task-task-2") == nil {
		t.Fatal("selecting day 6 should display task on day 6")
	}
}

func TestCalendarGridColumnsEqualWidth(t *testing.T) {
	month := time.Date(2026, time.December, 1, 0, 0, 0, 0, time.Local)
	host := testHost(t, &appState{Month: float64(month.Unix()), SelectedDay: float64(month.Unix()), LunarByDay: map[string]string{}, HolidayByDay: map[string]string{}})
	app := nsgotest.Start(t, Root, nsgotest.Host(host))

	d1 := app.Find("id:day-2026-12-01")
	d2 := app.Find("id:day-2026-12-02")
	d10 := app.Find("id:day-2026-12-10")
	if d1 == nil || d2 == nil || d10 == nil {
		t.Fatal("expected calendar day cells to exist")
	}
	w1 := d1.Bounds().Size.Width
	w2 := d2.Bounds().Size.Width
	w10 := d10.Bounds().Size.Width
	if diff := w1 - w2; diff > 2 || diff < -2 {
		t.Fatalf("day columns not equal width: d1=%.1f d2=%.1f d10=%.1f", w1, w2, w10)
	}
	if diff := w2 - w10; diff > 2 || diff < -2 {
		t.Fatalf("1-digit vs 2-digit column width drift: d2=%.1f d10=%.1f", w2, w10)
	}
	// 确认底部悬浮栏三枚 Tab 按钮各自获得充裕宽度（避免固定栏宽度坍缩）
	tabBtn := app.Find("role:button 日历")
	if tabBtn == nil || tabBtn.Bounds().Size.Width < 70 {
		t.Fatalf("floating tab bar button collapsed: %v", tabBtn)
	}
}

func TestTaskToggleUpdatesTheList(t *testing.T) {
	month := time.Date(2026, time.December, 1, 0, 0, 0, 0, time.Local)
	item := task{ID: "task-1", Title: "Read", Date: float64(month.Add(9 * time.Hour).Unix()), Category: "study"}
	host := testHost(t, &appState{Items: []task{item}, Month: float64(month.Unix()), SelectedDay: float64(month.Unix()), LunarByDay: map[string]string{}, HolidayByDay: map[string]string{}})
	app := nsgotest.Start(t, Root, nsgotest.Host(host))
	app.Press("role:button 清单")
	app.Press("role:button 标记为已完成")
	app.Settle()
	if app.Find("role:button 标记为未完成") == nil {
		t.Fatal("completed task did not expose the undo action")
	}
}

func TestTaskEditorSavesChanges(t *testing.T) {
	month := time.Date(2026, time.December, 1, 0, 0, 0, 0, time.Local)
	item := task{ID: "task-1", Title: "Read", Date: float64(month.Add(9 * time.Hour).Unix()), Category: "study"}
	host := testHost(t, &appState{Items: []task{item}, Month: float64(month.Unix()), SelectedDay: float64(month.Unix()), LunarByDay: map[string]string{}, HolidayByDay: map[string]string{}})
	app := nsgotest.Start(t, Root, nsgotest.Host(host))
	app.Press("id:task-task-1")
	app.Clear("id:task-title")
	app.Type("id:task-title", "Reviewed")
	app.Press("role:button 保存")
	app.Settle()
	if app.Find("text:Reviewed") == nil {
		t.Fatal("saved task title was not rendered")
	}
}

func TestTaskOpensEditor(t *testing.T) {
	month := time.Date(2026, time.December, 1, 0, 0, 0, 0, time.Local)
	item := task{ID: "task-1", Title: "Read", Date: float64(month.Add(9 * time.Hour).Unix()), Category: "study"}
	host := testHost(t, &appState{Items: []task{item}, Month: float64(month.Unix()), SelectedDay: float64(month.Unix()), LunarByDay: map[string]string{}, HolidayByDay: map[string]string{}})
	app := nsgotest.Start(t, Root, nsgotest.Host(host))
	app.Press("id:task-task-1")
	app.Settle()
	if got := app.Find("id:task-title").Text; got != "Read" {
		t.Fatalf("editor title = %q, want Read", got)
	}
}

func TestHolidayAndWorkdayBadgesPersistAcrossStates(t *testing.T) {
	month := time.Date(2026, time.October, 1, 0, 0, 0, 0, time.Local)
	selected := time.Date(2026, time.October, 5, 0, 0, 0, 0, time.Local)
	itemOnHoliday := task{
		ID:       "task-oct2",
		Title:    "值班",
		Date:     float64(time.Date(2026, time.October, 2, 10, 0, 0, 0, time.Local).Unix()),
		Category: "work",
	}
	host := testHost(t, &appState{
		Items:        []task{itemOnHoliday},
		Month:        float64(month.Unix()),
		SelectedDay:  float64(selected.Unix()),
		ShowLunar:    false, // 关闭农历时，法定节假日正日与休/班角标仍应保留
		ShowFestival: true,
		LunarByDay: map[string]string{
			"2026-10-01": "廿一",
			"2026-10-05": "廿五",
			"2026-10-08": "廿八",
			"2026-10-10": "九月",
		},
		HolidayByDay: map[string]string{
			"2026-10-08": "寒露",
		},
		FestivalByDay: map[string]string{
			"2026-10-01": "国庆节",
		},
		HolidayBadgeByDay: map[string]string{
			"2026-10-01": "休",
			"2026-10-02": "休",
			"2026-10-05": "休",
			"2026-10-10": "班",
		},
	})
	app := nsgotest.Start(t, Root, nsgotest.Host(host))

	// 1. 普通放假日：右上角「休」+ 底部法定节日名「国庆节」
	if got := app.Find("id:badge-2026-10-01"); got == nil || got.Text != "休" {
		t.Fatalf("2026-10-01 badge = %v, want 休", got)
	}
	if app.Find("text:国庆节") == nil {
		t.Fatal("expected legal festival name 国庆节 to remain visible even when ShowLunar is false")
	}

	// 2. 有待办事项的放假日：方牌右上角仍保留「休」
	if got := app.Find("id:badge-2026-10-02"); got == nil || got.Text != "休" {
		t.Fatalf("2026-10-02 (with task) badge = %v, want 休", got)
	}

	// 3. 选中的放假日：选中态不遮挡「休」
	if got := app.Find("id:badge-2026-10-05"); got == nil || got.Text != "休" {
		t.Fatalf("2026-10-05 (selected) badge = %v, want 休", got)
	}

	// 4. 补班周六：右上角「班」
	if got := app.Find("id:badge-2026-10-10"); got == nil || got.Text != "班" {
		t.Fatalf("2026-10-10 workday badge = %v, want 班", got)
	}

	// 5. 关闭农历后普通节气与农历不显示
	if len(app.Query("text:寒露")) != 0 {
		t.Fatal("solar term 寒露 should be hidden when ShowLunar is false")
	}

	// 6. 选中日与补班日（带边框）列宽仍与普通日严格等宽
	wNormal := app.Find("id:day-2026-10-08").Bounds().Size.Width
	wSelected := app.Find("id:day-2026-10-05").Bounds().Size.Width
	wWorkday := app.Find("id:day-2026-10-10").Bounds().Size.Width
	if diff := wSelected - wNormal; diff > 1 || diff < -1 {
		t.Fatalf("selected column width drifted: selected=%.1f normal=%.1f", wSelected, wNormal)
	}
	if diff := wWorkday - wNormal; diff > 1 || diff < -1 {
		t.Fatalf("workday column width drifted: workday=%.1f normal=%.1f", wWorkday, wNormal)
	}
}

func TestLunarSwitchIsVisibleAndTogglesInSettings(t *testing.T) {
	month := time.Date(2026, time.December, 1, 0, 0, 0, 0, time.Local)
	host := testHost(t, &appState{
		Month:        float64(month.Unix()),
		SelectedDay:  float64(month.Unix()),
		ShowLunar:    true,
		LunarByDay:   map[string]string{},
		HolidayByDay: map[string]string{},
	})
	app := nsgotest.Start(t, Root, nsgotest.Host(host))

	app.Press("role:button 设置")
	sw := app.Find("id:show-lunar-switch")
	if sw == nil {
		t.Fatal("settings should render the lunar switch")
	}
	if sw.Bounds().Size.Width <= 0 || sw.Bounds().Size.Height <= 0 {
		t.Fatalf("lunar switch has no size: %+v", sw.Bounds().Size)
	}
	track := sw.Children[0].Bounds()
	if track.Size.Width < 30 || track.Size.Height < 16 {
		t.Fatalf("lunar switch track collapsed: %+v", track.Size)
	}
	if !sw.Props.Checked {
		t.Fatal("lunar switch should start checked")
	}

	app.Press("id:show-lunar-switch")
	if got := app.Find("id:show-lunar-switch"); got == nil || got.Props.Checked {
		t.Fatalf("lunar switch after press = %v, want unchecked", got)
	}
}

func TestFestivalSwitchShowsAndHidesFestivals(t *testing.T) {
	month := time.Date(2026, time.December, 1, 0, 0, 0, 0, time.Local)
	selected := time.Date(2026, time.December, 25, 0, 0, 0, 0, time.Local)
	host := testHost(t, &appState{
		Month:         float64(month.Unix()),
		SelectedDay:   float64(selected.Unix()),
		ShowLunar:     true,
		ShowFestival:  true,
		LunarByDay:    map[string]string{"2026-12-25": "十七"},
		HolidayByDay:  map[string]string{},
		FestivalByDay: map[string]string{"2026-12-25": "圣诞节"},
	})
	app := nsgotest.Start(t, Root, nsgotest.Host(host))

	if app.Find("text:圣诞节") == nil {
		t.Fatal("festival 圣诞节 should be visible on the calendar when enabled")
	}

	app.Press("role:button 设置")
	sw := app.Find("id:show-festival-switch")
	if sw == nil {
		t.Fatal("settings should render the festival switch")
	}
	if sw.Bounds().Size.Width <= 0 || sw.Bounds().Size.Height <= 0 {
		t.Fatalf("festival switch has no size: %+v", sw.Bounds().Size)
	}
	if !sw.Props.Checked {
		t.Fatal("festival switch should start checked")
	}

	app.Press("id:show-festival-switch")
	app.Press("role:button 日历")
	if len(app.Query("text:圣诞节")) != 0 {
		t.Fatal("festival 圣诞节 should be hidden after disabling the festival switch")
	}
	if app.Find("text:十七") == nil {
		t.Fatal("lunar label 十七 should stay visible when only festivals are disabled")
	}

	app.Press("role:button 设置")
	app.Press("id:show-festival-switch")
	app.Press("role:button 日历")
	if app.Find("text:圣诞节") == nil {
		t.Fatal("festival 圣诞节 should reappear after re-enabling the festival switch")
	}
}

func TestTodayFestivalSublabelAlignsWithOtherDays(t *testing.T) {
	now := time.Now()
	month := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.Local)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)
	otherDay, lunarDay := 1, 2
	if today.Day() == 1 {
		otherDay, lunarDay = 2, 3
	}
	other := time.Date(now.Year(), now.Month(), otherDay, 0, 0, 0, 0, time.Local)
	lunar := time.Date(now.Year(), now.Month(), lunarDay, 0, 0, 0, 0, time.Local)
	host := testHost(t, &appState{
		Month:         float64(month.Unix()),
		SelectedDay:   float64(today.Unix()),
		ShowLunar:     true,
		ShowFestival:  true,
		LunarByDay:    map[string]string{dayKey(today): "十七", dayKey(lunar): "十六"},
		HolidayByDay:  map[string]string{},
		FestivalByDay: map[string]string{dayKey(today): "圣诞节", dayKey(other): "平安夜"},
	})
	app := nsgotest.Start(t, Root, nsgotest.Host(host))

	todayLabel := app.Find("text:圣诞节")
	subOffset := func(day time.Time, label *nsgotest.View) float64 {
		cell := app.Find("id:day-" + dayKey(day))
		return float64(label.Bounds().Origin.Y - cell.Bounds().Origin.Y)
	}
	todayOffset := subOffset(today, todayLabel)
	for _, pair := range []struct {
		name  string
		day   time.Time
		label *nsgotest.View
	}{
		{"festival", other, app.Find("text:平安夜")},
		{"lunar", lunar, app.Find("text:十六")},
	} {
		if diff := todayOffset - subOffset(pair.day, pair.label); diff > 0.5 || diff < -0.5 {
			t.Fatalf("today sublabel misaligned with %s sublabel: todayOffset=%.1f %sOffset=%.1f", pair.name, todayOffset, pair.name, subOffset(pair.day, pair.label))
		}
	}
}

func TestSettingsSundayGridWithHiddenAdjacentDays(t *testing.T) {
	month := time.Date(2026, time.December, 1, 0, 0, 0, 0, time.Local)
	s := &appState{Month: float64(month.Unix()), SelectedDay: float64(month.Unix()), ShowLunar: true, ShowFestival: true, DefaultTime: -1, ConfirmDelete: true, AppVersion: "1.0", AppBuild: "1", NotificationState: "已允许"}
	app := nsgotest.Start(t, Root, nsgotest.Host(testHost(t, s)))
	app.Press("role:button 设置")
	app.Settle()
	app.Screenshot("settings-calendar")
	app.Press("role:button 每周开始于")
	app.Press("role:button 周日")
	app.Press("id:adjacent-switch")
	app.ScrollIntoView("role:button 意见反馈")
	app.Settle()
	app.Screenshot("settings-tasks")
	app.Press("role:button 日历")
	if app.Exists("id:day-2026-11-30") {
		t.Fatal("hidden November date is still interactive")
	}
	first, eighth, sixth := app.Find("id:day-2026-12-01"), app.Find("id:day-2026-12-08"), app.Find("id:day-2026-12-06")
	if first.Bounds().Origin.X != eighth.Bounds().Origin.X || sixth.Bounds().Origin.Y <= first.Bounds().Origin.Y {
		t.Fatal("Sunday must start the next row without shifting Tuesday into a hidden column")
	}
}

func TestHiddenTasksKeepProgressWithoutEmptyHeaders(t *testing.T) {
	month := time.Date(2026, time.December, 1, 0, 0, 0, 0, time.Local)
	s := &appState{Month: float64(month.Unix()), HideCompleted: true, Items: []task{
		{ID: "one", Date: float64(month.Unix()), Done: true},
		{ID: "two", Date: float64(month.AddDate(0, 0, 1).Unix())},
	}}
	if rows := s.listEntries(); len(rows) != 2 || rows[0].ID != "day-2026-12-02" || rows[0].Count != 1 || rows[1].Task.ID != "two" {
		t.Fatalf("unexpected grouped list: %+v", rows)
	}
	if _, visible := s.daySummaryOn(month); visible || len(s.monthItems()) != 1 {
		t.Fatal("completed task still shown in calendar")
	}
	if counts := s.counts(month); counts.pending != 1 || counts.done != 1 {
		t.Fatalf("filter changed monthly progress: %+v", counts)
	}
}

func TestNewTaskTimeAtYearBoundary(t *testing.T) {
	now := time.Date(2026, time.December, 31, 23, 45, 0, 0, time.Local)
	selected := now.AddDate(0, 0, -2)
	s := &appState{SelectedDay: float64(selected.Unix())}
	for _, c := range []struct {
		mode    string
		minutes int
		want    string
	}{
		{"tomorrow", 0, "2027-01-01 00:00"}, {"selected", 575, "2026-12-29 09:35"},
		{"today", -1, "2027-01-01 00:00"}, {"context", -1, "2026-12-29 09:00"},
	} {
		s.DefaultDate, s.DefaultTime = c.mode, c.minutes
		if got := s.newTaskDate(selected, now).Format("2006-01-02 15:04"); got != c.want {
			t.Errorf("%s: got %s, want %s", c.mode, got, c.want)
		}
	}
}

func TestDeleteCanBeCancelledWithoutLosingDraft(t *testing.T) {
	month := time.Date(2026, time.December, 1, 0, 0, 0, 0, time.Local)
	s := &appState{Month: float64(month.Unix()), SelectedDay: float64(month.Unix()), ConfirmDelete: true,
		Items: []task{{ID: "one", Title: "Read", Date: float64(month.Unix()), Category: "study"}}}
	app := nsgotest.Start(t, Root, nsgotest.Host(testHost(t, s)), nsgotest.Size(390, 1100))
	app.Press("id:task-one")
	app.Clear("id:task-title")
	app.Type("id:task-title", "Keep")
	app.Submit("id:task-title")
	app.ScrollIntoView("role:button 删除待办")
	app.Press("role:button 删除待办")
	app.Settle()
	app.ScrollIntoView("role:button 保留")
	app.Press("role:button 保留")
	if len(s.Items) != 1 || app.Find("id:task-title").Text != "Keep" {
		t.Fatal("cancelling deletion discarded the item or its draft")
	}
	app.ScrollIntoView("role:button 删除待办")
	app.Press("role:button 删除待办")
	app.ScrollIntoView("role:button 确认删除")
	app.Press("role:button 确认删除")
	app.Settle()
	if len(s.Items) != 0 || app.Exists("id:task-one") {
		t.Fatal("confirmed deletion did not remove the item")
	}
}

func testHost(t *testing.T, state *appState) *core.Host {
	t.Helper()
	initial, err := json.Marshal(state)
	if err != nil {
		t.Fatal(err)
	}
	host := core.NewHost()
	if err := host.SetParams(map[string]any{"state": string(initial)}); err != nil {
		t.Fatal(err)
	}
	host.Handle("action", func(call *core.HostCall) {
		payload := call.Data.(map[string]any)
		switch payload["type"] {
		case "shift-month":
			month := time.Unix(int64(state.Month), 0).In(time.Local)
			delta := int(payload["delta"].(float64))
			next := month.AddDate(0, delta, 0)
			state.Month = float64(time.Date(next.Year(), next.Month(), 1, 0, 0, 0, 0, time.Local).Unix())
			state.SelectedDay = state.Month
		case "select-day":
			day := time.Unix(int64(payload["date"].(float64)), 0).In(time.Local)
			state.SelectedDay = float64(time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, time.Local).Unix())
			state.Month = float64(time.Date(day.Year(), day.Month(), 1, 0, 0, 0, 0, time.Local).Unix())
		case "toggle":
			for i := range state.Items {
				if state.Items[i].ID == payload["id"] {
					state.Items[i].Done = !state.Items[i].Done
				}
			}
		case "preference":
			switch payload["key"] {
			case "sundayFirst":
				state.SundayFirst = payload["value"].(bool)
			case "hideAdjacent":
				state.HideAdjacent = payload["value"].(bool)
			}
		case "delete":
			for i, item := range state.Items {
				if item.ID == payload["id"] {
					state.Items = append(state.Items[:i], state.Items[i+1:]...)
					break
				}
			}
		case "show-lunar":
			state.ShowLunar = payload["value"].(bool)
		case "show-festival":
			state.ShowFestival = payload["value"].(bool)
		case "save":
			item := task{ID: payload["id"].(string), Title: payload["title"].(string), Note: payload["note"].(string), Date: payload["date"].(float64), Category: payload["category"].(string), Done: payload["done"].(bool), Reminder: payload["reminder"].(bool)}
			item.SubscriptionIcon, _ = payload["subscriptionIcon"].(string)
			if term, ok := payload["subscriptionTerm"].(map[string]any); ok {
				item.SubscriptionTerm = &subscriptionTerm{Start: term["start"].(float64), Months: int(term["months"].(float64))}
			}
			item.ReminderLead = int(payload["reminderLead"].(float64))
			if item.SubscriptionIcon != "" {
				day := time.Unix(int64(item.Date), 0).In(time.Local)
				state.SelectedDay = float64(time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, time.Local).Unix())
				state.Month = float64(time.Date(day.Year(), day.Month(), 1, 0, 0, 0, 0, time.Local).Unix())
			}
			if item.ID == "" {
				item.ID = "new"
			}
			found := false
			for i := range state.Items {
				if state.Items[i].ID == item.ID {
					state.Items[i] = item
					found = true
				}
			}
			if !found {
				state.Items = append(state.Items, item)
			}
		}
		updated, err := json.Marshal(state)
		if err != nil {
			call.Reject(err)
			return
		}
		response, _ := json.Marshal(map[string]string{"state": string(updated)})
		call.Resolve(string(response))
	})
	return host
}
