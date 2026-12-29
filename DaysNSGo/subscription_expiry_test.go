package main

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/base/locales"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestSubscriptionExpiryCalendarMonths(t *testing.T) {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, start, want string
		months            int
	}{
		{"same day across DST", "2027-02-15 09:30", "2027-03-15 09:30", 1},
		{"short month", "2027-01-31 09:30", "2027-02-28 09:30", 1},
		{"leap February", "2028-01-31 09:30", "2028-02-29 09:30", 1},
		{"new year", "2027-12-31 09:30", "2028-01-31 09:30", 1},
		{"quarter clamps at destination", "2027-01-31 09:30", "2027-04-30 09:30", 3},
		{"annual leap day", "2028-02-29 09:30", "2029-02-28 09:30", 12},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const layout = "2006-01-02 15:04"
			start, err := time.ParseInLocation(layout, tc.start, loc)
			if err != nil {
				t.Fatal(err)
			}
			if got := (expirySchedule{start, tc.months}).end(); got.Format(layout) != tc.want || got.Location() != loc {
				t.Fatalf("expiry = %v; want %s in %v", got, tc.want, loc)
			}
		})
	}
}

func TestSubscriptionExpiryFromTermAndManualOverride(t *testing.T) {
	month := time.Date(2027, 1, 1, 0, 0, 0, 0, time.Local)
	start := month.AddDate(0, 0, 30)
	s := &appState{Month: float64(month.Unix()), SelectedDay: float64(start.Unix()), DefaultTime: 9*60 + 30, DefaultDate: "selected"}
	var january18, april21 string
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		january18 = locales.CalendarDay(cx, time.Date(2027, 1, 18, 0, 0, 0, 0, time.UTC))
		april21 = locales.CalendarDay(cx, time.Date(2027, 4, 21, 0, 0, 0, 0, time.UTC))
		return Root(cx)
	}, nsgotest.Host(testHost(t, s)))
	press := func(selector string) {
		app.ScrollIntoView(selector)
		app.Press(selector)
		app.Settle()
	}
	preview := func(want string) {
		t.Helper()
		if got := app.Find("id:subscription-expiry-preview").Text; got != want {
			t.Fatalf("expiry preview = %q, want %q", got, want)
		}
	}
	savedExpiry := func(date string, months int) {
		t.Helper()
		if len(s.Items) != 1 {
			t.Fatalf("expected one subscription, got %d", len(s.Items))
		}
		item := s.Items[0]
		if got := time.Unix(int64(item.Date), 0).In(time.Local).Format("2006-01-02 15:04"); got != date+" 09:30" {
			t.Fatalf("saved expiry = %s, want %s 09:30", got, date)
		}
		term := item.SubscriptionTerm
		if (months == 0 && term != nil) || (months != 0 && (term == nil || term.Months != months)) {
			t.Fatalf("saved term = %+v, want %d months", term, months)
		}
		if s.selected().Format(time.DateOnly) != date || !app.Exists("id:expiry-"+date+"-netease") {
			t.Fatalf("expected calendar selection and service tile on %s", date)
		}
	}

	app.Press("role:button 新建待办或订阅")
	app.Press("role:button 订阅")
	app.Press("role:button 网易云音乐")
	press("role:button /^1 个月$/")
	preview("2027年2月28日  09:30")
	app.Screenshot("subscription-auto-expiry")
	press("role:button 保存")
	savedExpiry("2027-02-28", 1)
	if _, exists := s.daySummaryOn(start); exists {
		t.Fatal("the opening date must not show a subscription tile")
	}
	app.Screenshot("subscription-monthly-calendar")

	press("id:task-new")
	preview("2027年2月28日  09:30")
	press("id:subscription-start")
	app.Press("role:button " + january18)
	app.Settle()
	preview("2027年2月18日  09:30")
	press("role:button /^3 个月$/")
	preview("2027年4月18日  09:30")
	press("role:button 保存")
	savedExpiry("2027-04-18", 3)

	press("id:task-new")
	press("role:button 自定义日期")
	press("id:task-date")
	app.Press("role:button " + april21)
	app.Settle()
	press("role:button 保存")
	savedExpiry("2027-04-21", 0)
	if app.Exists("id:expiry-2027-04-18-netease") {
		t.Fatal("service tile stayed on the old expiry date")
	}
}
