package main

import (
	"encoding/json"
	"fmt"
	"sort"
	"time"

	"github.com/nsgo-dev/nsgo/core"
)

type task struct {
	ID       string  `json:"id"`
	Title    string  `json:"title"`
	Note     string  `json:"note"`
	Date     float64 `json:"date"`
	Category string  `json:"category"`
	Done     bool    `json:"done"`
	Reminder bool    `json:"reminder"`
}

type listEntry struct {
	ID     string
	Header bool
	Day    time.Time
	Count  int
	Task   task
}

type daySummary struct {
	PrimaryCategory string
	Total           int
	Done            int
	AllDone         bool
}

type appState struct {
	Items            []task            `json:"items"`
	Month            float64           `json:"month"`
	SelectedDay      float64           `json:"selectedDay"`
	ShowLunar        bool              `json:"showLunar"`
	LunarByDay       map[string]string `json:"lunarByDay"`
	HolidayByDay     map[string]string `json:"holidayByDay"`
	LunarDetailByDay map[string]string `json:"lunarDetailByDay"`
}

type editorState struct {
	ID       string
	Title    *core.Signal[string]
	Note     *core.Signal[string]
	Date     *core.Signal[time.Time]
	Category *core.Signal[string]
	Done     *core.Signal[bool]
	Reminder *core.Signal[bool]
}

func parseState(value any) *appState {
	var raw string
	switch value := value.(type) {
	case string:
		raw = value
	case map[string]any:
		if text, ok := value["state"].(string); ok {
			raw = text
		} else if text, ok := value["json"].(string); ok {
			raw = text
		}
	}
	var state appState
	if raw != "" && json.Unmarshal([]byte(raw), &state) == nil && state.Month > 0 {
		if state.LunarByDay == nil {
			state.LunarByDay = map[string]string{}
		}
		if state.HolidayByDay == nil {
			state.HolidayByDay = map[string]string{}
		}
		if state.LunarDetailByDay == nil {
			state.LunarDetailByDay = map[string]string{}
		}
		return &state
	}

	now := time.Now()
	start := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	day := now.Day()
	if day < 4 {
		day = 4
	}
	if day > 24 {
		day = 24
	}
	at := func(d, h, m int) float64 {
		return float64(time.Date(now.Year(), now.Month(), d, h, m, 0, 0, now.Location()).Unix())
	}
	return &appState{
		Items: []task{
			{ID: "sample-1", Title: "整理季度目标", Note: "同步里程碑", Date: at(2, 10, 0), Category: "work", Done: true},
			{ID: "sample-2", Title: "晨跑 5 公里", Date: at(6, 7, 30), Category: "sport", Done: true},
			{ID: "sample-3", Title: "晨会同步进度", Note: "确认本周排期", Date: at(day, 9, 30), Category: "work", Reminder: true},
			{ID: "sample-4", Title: "交水电费", Date: at(minInt(day+1, 28), 10, 0), Category: "life", Reminder: true},
			{ID: "sample-5", Title: "牙医复诊", Date: at(minInt(day+4, 28), 15, 0), Category: "health", Reminder: true},
			{ID: "sample-6", Title: "阅读 30 分钟", Date: at(minInt(day+6, 28), 21, 0), Category: "study"},
		},
		Month:            float64(start.Unix()),
		SelectedDay:      float64(time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()).Unix()),
		ShowLunar:        true,
		LunarByDay:       map[string]string{},
		HolidayByDay:     map[string]string{},
		LunarDetailByDay: map[string]string{},
	}
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func listEntries(items []task) []listEntry {
	ordered := append([]task(nil), items...)
	sort.Slice(ordered, func(i, j int) bool { return ordered[i].Date < ordered[j].Date })
	entries := make([]listEntry, 0, len(ordered)*2)
	for start := 0; start < len(ordered); {
		day := time.Unix(int64(ordered[start].Date), 0).In(time.Local)
		key := dayKey(day)
		end := start + 1
		for end < len(ordered) {
			date := time.Unix(int64(ordered[end].Date), 0).In(time.Local)
			if dayKey(date) != key {
				break
			}
			end++
		}
		entries = append(entries, listEntry{ID: "day-" + key, Header: true, Day: day, Count: end - start})
		for _, item := range ordered[start:end] {
			entries = append(entries, listEntry{ID: "task-" + item.ID, Task: item})
		}
		start = end
	}
	return entries
}

func (s *appState) month() time.Time {
	date := time.Unix(int64(s.Month), 0).In(time.Local)
	return time.Date(date.Year(), date.Month(), 1, 0, 0, 0, 0, time.Local)
}

func (s *appState) selected() time.Time {
	return time.Unix(int64(s.SelectedDay), 0).In(time.Local)
}

func (s *appState) dayItems(day time.Time) []task {
	items := make([]task, 0)
	for _, item := range s.Items {
		date := time.Unix(int64(item.Date), 0).In(day.Location())
		if date.Year() == day.Year() && date.YearDay() == day.YearDay() {
			items = append(items, item)
		}
	}
	return items
}

func (s *appState) monthItemsFor(month time.Time) []task {
	items := make([]task, 0)
	for _, item := range s.Items {
		date := time.Unix(int64(item.Date), 0).In(month.Location())
		if date.Year() == month.Year() && date.Month() == month.Month() {
			items = append(items, item)
		}
	}
	return items
}

func (s *appState) monthItems() []task {
	return s.monthItemsFor(s.month())
}

func (s *appState) monthPendingAndDone(month time.Time) (pending, done, total int) {
	items := s.monthItemsFor(month)
	for _, item := range items {
		if item.Done {
			done++
		} else {
			pending++
		}
	}
	return pending, done, len(items)
}

// daySummaryOn 汇总某天的待办：主分类优先取未完成事项（按时间最早），并判断是否全部完成。
func (s *appState) daySummaryOn(day time.Time) (daySummary, bool) {
	items := s.dayItems(day)
	if len(items) == 0 {
		return daySummary{}, false
	}
	sortTasks(items)
	doneCount := 0
	for _, item := range items {
		if item.Done {
			doneCount++
		}
	}
	return daySummary{
		PrimaryCategory: items[0].Category,
		Total:           len(items),
		Done:            doneCount,
		AllDone:         doneCount == len(items),
	}, true
}

func sortTasks(items []task) {
	sort.Slice(items, func(i, j int) bool {
		if items[i].Done != items[j].Done {
			return !items[i].Done
		}
		return items[i].Date < items[j].Date
	})
}

func sortTasksByDate(items []task) {
	sort.Slice(items, func(i, j int) bool {
		if items[i].Date != items[j].Date {
			return items[i].Date < items[j].Date
		}
		return items[i].ID < items[j].ID
	})
}

func dayKey(day time.Time) string { return day.Format("2006-01-02") }

func sameMonth(a, b time.Time) bool {
	return a.Year() == b.Year() && a.Month() == b.Month()
}

func sameDay(a, b time.Time) bool {
	return a.Year() == b.Year() && a.YearDay() == b.YearDay()
}

func relativeDayLabel(date time.Time) string {
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	target := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, date.Location())
	diff := int(target.Sub(today).Hours() / 24)
	switch diff {
	case 0:
		return fmt.Sprintf("今天 · %d月%d日", date.Month(), date.Day())
	case 1:
		return fmt.Sprintf("明天 · %d月%d日", date.Month(), date.Day())
	case -1:
		return fmt.Sprintf("昨天 · %d月%d日", date.Month(), date.Day())
	default:
		weekdays := []string{"周日", "周一", "周二", "周三", "周四", "周五", "周六"}
		return fmt.Sprintf("%s · %d月%d日", weekdays[date.Weekday()], date.Month(), date.Day())
	}
}

var categories = []string{"work", "life", "study", "sport", "health", "other"}

func categoryTitle(category string) string {
	switch category {
	case "work":
		return "工作"
	case "life":
		return "生活"
	case "study":
		return "学习"
	case "sport":
		return "运动"
	case "health":
		return "健康"
	default:
		return "其他"
	}
}

func categoryColor(category string) uint32 {
	switch category {
	case "work":
		return 0x2f6df6
	case "life":
		return 0xf5842c
	case "study":
		return 0x7b5af0
	case "sport":
		return 0x1bb673
	case "health":
		return 0xf14764
	default:
		return 0x22252b
	}
}

func categoryGradient(category string) (top, bottom uint32) {
	switch category {
	case "work":
		return 0x4f8eff, 0x245ce6
	case "life":
		return 0xffa347, 0xee6c1f
	case "study":
		return 0x9974ff, 0x6742e2
	case "sport":
		return 0x34d38a, 0x159d60
	case "health":
		return 0xff6b86, 0xe13554
	default:
		return 0x3b3f47, 0x181a1f
	}
}

// tileTilt 返回日历方牌的轻微物理倾角（-5° ~ +5°），呼应视频中灵动的立体图标贴纸感。
func tileTilt(day int) float32 {
	tilts := []float32{-4.5, 4.0, -3.5, 5.0, -4.0, 3.5}
	return tilts[day%len(tilts)]
}
