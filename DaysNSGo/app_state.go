package main

import (
	"encoding/json"
	"fmt"
	"sort"
	"time"

	"github.com/nsgo-dev/nsgo/core"
)

type task struct {
	ID               string            `json:"id"`
	Title            string            `json:"title"`
	Note             string            `json:"note"`
	Date             float64           `json:"date"`
	Category         string            `json:"category"`
	Done             bool              `json:"done"`
	Reminder         bool              `json:"reminder"`
	ReminderLead     int               `json:"reminderLead"`
	SubscriptionIcon string            `json:"subscriptionIcon,omitempty"`
	SubscriptionTerm *subscriptionTerm `json:"subscriptionTerm,omitempty"`
}

type subscriptionTerm struct {
	Start  float64 `json:"start"`
	Months int     `json:"months"`
}

type listEntry struct {
	ID     string
	Header bool
	Day    time.Time
	Count  int
	Task   task
}

type daySummary struct {
	Primary       task
	Subscriptions int
	AllDone       bool
}

type appState struct {
	Items                   []task            `json:"items"`
	Month                   float64           `json:"month"`
	SelectedDay             float64           `json:"selectedDay"`
	ShowLunar               bool              `json:"showLunar"`
	ShowFestival            bool              `json:"showFestival"`
	SundayFirst             bool              `json:"sundayFirst"`
	Weekend                 string            `json:"weekend"`
	HideAdjacent            bool              `json:"hideAdjacent"`
	DefaultTime             int               `json:"defaultTime"`
	DefaultLead             int               `json:"defaultLead"`
	DefaultReminder         bool              `json:"defaultReminder"`
	NotificationState       string            `json:"notificationState"`
	CanRequestNotifications bool              `json:"canRequestNotifications"`
	DefaultCategory         string            `json:"defaultCategory"`
	DefaultDate             string            `json:"defaultDate"`
	HideCompleted           bool              `json:"hideCompleted"`
	ConfirmDelete           bool              `json:"confirmDelete"`
	AppVersion              string            `json:"appVersion"`
	AppBuild                string            `json:"appBuild"`
	LunarByDay              map[string]string `json:"lunarByDay"`
	HolidayByDay            map[string]string `json:"holidayByDay"`
	FestivalByDay           map[string]string `json:"festivalByDay"`
	HolidayBadgeByDay       map[string]string `json:"holidayBadgeByDay"`
	LunarDetailByDay        map[string]string `json:"lunarDetailByDay"`
}

type editorState struct {
	ID            string
	Title         *core.Signal[string]
	Subscription  *core.Signal[bool]
	Service       *core.Signal[string]
	Note          *core.Signal[string]
	Date          *core.Signal[time.Time]
	Expiry        *core.Signal[expirySchedule]
	Category      *core.Signal[string]
	Done          *core.Signal[bool]
	Reminder      *core.Signal[bool]
	ReminderLead  *core.Signal[int]
	ConfirmDelete bool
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
	state := appState{ShowFestival: true, DefaultTime: -1, ConfirmDelete: true}
	if raw != "" && json.Unmarshal([]byte(raw), &state) == nil && state.Month > 0 {
		if state.LunarByDay == nil {
			state.LunarByDay = map[string]string{}
		}
		if state.HolidayByDay == nil {
			state.HolidayByDay = map[string]string{}
		}
		if state.FestivalByDay == nil {
			state.FestivalByDay = map[string]string{}
		}
		if state.HolidayBadgeByDay == nil {
			state.HolidayBadgeByDay = map[string]string{}
		}
		if state.LunarDetailByDay == nil {
			state.LunarDetailByDay = map[string]string{}
		}
		return &state
	}

	now := time.Now()
	start := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	return &appState{
		Month:             float64(start.Unix()),
		SelectedDay:       float64(time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()).Unix()),
		ShowLunar:         true,
		DefaultTime:       -1,
		ConfirmDelete:     true,
		ShowFestival:      true,
		LunarByDay:        map[string]string{},
		HolidayByDay:      map[string]string{},
		FestivalByDay:     map[string]string{},
		HolidayBadgeByDay: map[string]string{},
		LunarDetailByDay:  map[string]string{},
	}
}

func (s *appState) listEntries() []listEntry {
	ordered := make([]task, 0, len(s.Items))
	for _, item := range s.Items {
		if !s.HideCompleted || !item.Done {
			ordered = append(ordered, item)
		}
	}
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
		if s.HideCompleted && item.Done {
			continue
		}
		date := time.Unix(int64(item.Date), 0).In(day.Location())
		if date.Year() == day.Year() && date.YearDay() == day.YearDay() {
			items = append(items, item)
		}
	}
	return items
}

func (s *appState) monthItems() []task {
	month := s.month()
	var items []task
	for _, item := range s.Items {
		if (!s.HideCompleted || !item.Done) && sameMonth(time.Unix(int64(item.Date), 0).In(month.Location()), month) {
			items = append(items, item)
		}
	}
	return items
}

// 订阅只计到期数，不计入待办进度。隐藏完成项不影响统计。
type itemCounts struct{ pending, done, subscriptions int }

func (s *appState) counts(month time.Time) (counts itemCounts) {
	for _, item := range s.Items {
		if !month.IsZero() && !sameMonth(time.Unix(int64(item.Date), 0).In(month.Location()), month) {
			continue
		}
		switch {
		case item.SubscriptionIcon != "":
			counts.subscriptions++
		case item.Done:
			counts.done++
		default:
			counts.pending++
		}
	}
	return counts
}

func (c itemCounts) showsExpiries() bool {
	return c.pending+c.done == 0 && c.subscriptions > 0
}

func (c itemCounts) heroCount() int {
	if c.showsExpiries() {
		return c.subscriptions
	}
	return c.pending
}

// 同一天优先展示最早到期的订阅，其次是未完成待办。
func (s *appState) daySummaryOn(day time.Time) (daySummary, bool) {
	var summary daySummary
	found := false
	for _, item := range s.Items {
		if (s.HideCompleted && item.Done) || !sameDay(time.Unix(int64(item.Date), 0).In(day.Location()), day) {
			continue
		}
		if item.SubscriptionIcon != "" {
			summary.Subscriptions++
		}
		if !found || precedesOnCalendar(item, summary.Primary) {
			summary.Primary = item
		}
		found = true
	}
	summary.AllDone = summary.Primary.Done
	return summary, found
}

func precedesOnCalendar(a, b task) bool {
	if (a.SubscriptionIcon != "") != (b.SubscriptionIcon != "") {
		return a.SubscriptionIcon != ""
	}
	if a.Done != b.Done {
		return !a.Done
	}
	return a.Date < b.Date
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
