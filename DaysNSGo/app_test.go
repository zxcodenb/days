package main

import (
	"encoding/json"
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

func TestVerticalSwipeChangesMonth(t *testing.T) {
	month := time.Date(2026, time.December, 1, 0, 0, 0, 0, time.Local)
	host := testHost(t, &appState{Month: float64(month.Unix()), SelectedDay: float64(month.Unix()), LunarByDay: map[string]string{}, HolidayByDay: map[string]string{}})
	app := nsgotest.Start(t, Root, nsgotest.Host(host))
	app.Pan("id:calendar-card", core.Point{Y: -120})
	app.Advance(time.Second)
	if got := app.Find("id:month-title").Text; got != "1月 2027" {
		t.Fatalf("after upward swipe title = %q, want 1月 2027", got)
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
		case "save":
			item := task{ID: payload["id"].(string), Title: payload["title"].(string), Note: payload["note"].(string), Date: payload["date"].(float64), Category: payload["category"].(string), Done: payload["done"].(bool), Reminder: payload["reminder"].(bool)}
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
