package main

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/base/locales"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestSubscriptionExpiryMovesWithEdit(t *testing.T) {
	month := time.Date(2027, 1, 1, 0, 0, 0, 0, time.Local)
	s := &appState{Month: float64(month.Unix()), SelectedDay: float64(month.Unix()), DefaultTime: 9*60 + 30, ConfirmDelete: true}
	var next string
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		next = locales.CalendarDay(cx, time.Date(2027, 1, 18, 0, 0, 0, 0, time.UTC))
		return Root(cx)
	}, nsgotest.Host(testHost(t, s)))
	app.Press("role:button 新建待办或订阅")
	app.Press("role:button 订阅")
	app.Settle()
	app.Screenshot("service-picker")
	app.Press("role:button 网易云音乐")
	app.Settle()
	app.Screenshot("subscription-editor")
	app.ScrollIntoView("role:button 保存")
	app.Press("role:button 保存")
	app.Settle()
	if !app.Exists("id:expiry-2027-01-01-netease") || !app.Exists("text:09:30") || app.Exists("role:button 标记为已完成") {
		t.Fatal("subscription should show its service and expiry time instead of a completion control")
	}
	if got := app.Find("id:hero-pending-count").Text; got != "1" {
		t.Fatalf("expected one expiring subscription, got %q", got)
	}
	app.Screenshot("subscription-expiry")
	app.Press("id:task-new")
	app.Press("id:task-date")
	app.Settle()
	app.Press("role:button " + next)
	app.Settle()
	app.ScrollIntoView("role:button 保存")
	app.Press("role:button 保存")
	app.Settle()
	if app.Exists("id:expiry-2027-01-01-netease") || !app.Exists("id:expiry-2027-01-18-netease") || len(s.Items) != 1 || !app.Exists("text:09:30") {
		t.Fatal("editing expiry should move the existing subscription and preserve the time")
	}
	app.Press("id:task-new")
	app.ScrollIntoView("role:button 删除订阅")
	app.Press("role:button 删除订阅")
	app.ScrollIntoView("role:button 确认删除")
	app.Press("role:button 确认删除")
	app.Settle()
	if app.Exists("id:expiry-2027-01-18-netease") || len(s.Items) != 0 {
		t.Fatal("deleted subscription still shown")
	}
}

func TestSubscriptionPickerSearchAndRename(t *testing.T) {
	month := float64(time.Date(2027, 1, 1, 0, 0, 0, 0, time.Local).Unix())
	s := &appState{Month: month, SelectedDay: month}
	app := nsgotest.Start(t, Root, nsgotest.Host(testHost(t, s)))
	app.Press("role:button 新建待办或订阅")
	app.Press("role:button 订阅")
	app.Press("role:button AI")
	if !app.Exists("role:button ChatGPT") || app.Exists("role:button 网易云音乐") {
		t.Fatal("category filter did not narrow the catalog")
	}
	app.Type("id:service-search", "  B站 ")
	if app.Exists("role:button ChatGPT") || !app.Exists("role:button 哔哩哔哩") {
		t.Fatal("alias search should find services across categories")
	}
	app.Press("role:button 清空")
	app.Type("id:service-search", "Open AI")
	app.Settle()
	app.Screenshot("service-search")
	app.Press("role:button ChatGPT")
	app.Clear("id:task-title")
	app.Type("id:task-title", "家庭年卡")
	app.Press("id:service-field")
	app.Press("role:button 返回")
	app.ScrollIntoView("role:button 保存")
	app.Press("role:button 保存")
	app.Settle()
	if len(s.Items) != 1 || s.Items[0].Title != "家庭年卡" || !app.Exists("id:expiry-2027-01-01-chatgpt") {
		t.Fatal("renaming or cancelling the picker lost the selected icon or title")
	}
	app.Press("id:task-new")
	app.Press("id:service-field")
	if !app.Exists("text:已用服务") {
		t.Fatal("missing saved services")
	}
	app.Press("role:button ChatGPT")
	if app.Find("id:task-title").Text != "家庭年卡" {
		t.Fatal("reselecting the service replaced the edited title")
	}
	app.Press("id:service-field")
	app.Press("role:button /^云盘$/")
	app.Press("role:button 百度网盘")
	app.ScrollIntoView("role:button 保存")
	app.Press("role:button 保存")
	app.Settle()
	if len(s.Items) != 1 || !app.Exists("id:expiry-2027-01-01-baidu") || s.Items[0].Title != "百度网盘" {
		t.Fatal("service change should update the same subscription and calendar tile")
	}
}

func TestSubscriptionCustomSearchAndReuse(t *testing.T) {
	month := float64(time.Date(2027, 1, 1, 0, 0, 0, 0, time.Local).Unix())
	s := &appState{Month: month, SelectedDay: month}
	app := nsgotest.Start(t, Root, nsgotest.Host(testHost(t, s)))
	app.Press("role:button 新建待办或订阅")
	app.Press("role:button 订阅")
	// A double space is a period shortcut on the iOS keyboard.
	app.Type("id:service-search", " 桂花书社 ")
	if !app.Exists("text:没有匹配的服务") {
		t.Fatal("unexpected catalog match")
	}
	app.Screenshot("service-custom-search")
	app.Press("id:service-create")
	app.Settle()
	if got := app.Find("id:task-title").Text; got != "桂花书社" {
		t.Fatalf("custom search should fill the trimmed name, got %q", got)
	}
	app.ScrollIntoView("role:button 保存")
	app.Press("role:button 保存")
	app.Settle()
	if len(s.Items) != 1 || s.Items[0].Title != "桂花书社" {
		t.Fatalf("custom service was not saved: %+v", s.Items)
	}
	if !app.Exists(`id:expiry-2027-01-01-custom >> text:"桂"`) {
		t.Fatal("custom service initial missing from the expiry date")
	}
	app.Press("role:button 新建待办或订阅")
	app.Press("role:button 订阅")
	app.Press("role:button 桂花书社")
	if app.Find("id:task-title").Text != "桂花书社" {
		t.Fatal("saved custom service did not fill the new draft")
	}
}

func TestSubscriptionSharedDate(t *testing.T) {
	month := time.Date(2027, 1, 1, 0, 0, 0, 0, time.Local)
	at := func(day, hour int) float64 { return float64(time.Date(2027, 1, day, hour, 0, 0, 0, time.Local).Unix()) }
	s := &appState{Month: float64(month.Unix()), SelectedDay: float64(month.Unix()), HideCompleted: true, HolidayBadgeByDay: map[string]string{"2027-01-01": "休"}, Items: []task{
		{ID: "work", Title: "开会", Date: at(1, 8), Category: "work"},
		{ID: "music", Title: "Spotify", Date: at(1, 22), SubscriptionIcon: "spotify"},
		{ID: "vip", Title: "网易云会员", Date: at(1, 9), SubscriptionIcon: serviceForTitle("网易云会员")},
		{ID: "custom", Title: "读书会", Date: at(6, 0), SubscriptionIcon: serviceForTitle("读书会")},
		{ID: "cloud", Title: "iCloud+", Date: at(18, 8), SubscriptionIcon: "icloud"},
		{ID: "bili", Title: "哔哩哔哩", Date: at(21, 8), SubscriptionIcon: "bilibili"},
		{ID: "video", Title: "Netflix", Date: at(28, 8), SubscriptionIcon: "netflix"},
	}}
	if c := s.counts(month); c.pending != 1 || c.done != 0 || c.subscriptions != 6 {
		t.Fatalf("unexpected task progress %+v", c)
	}
	if summary, ok := s.daySummaryOn(month); !ok || summary.Subscriptions != 2 || summary.Primary.ID != "vip" {
		t.Fatalf("wrong primary service: %+v", summary)
	}
	app := nsgotest.Start(t, Root, nsgotest.Host(testHost(t, s)))
	app.Press("id:day-2027-01-01")
	app.Settle()
	for _, selector := range []string{"id:expiry-2027-01-01-netease", "id:badge-2027-01-01", "id:task-work", "id:task-vip", "id:task-music", "id:expiry-2027-01-06-custom", "text:读"} {
		if !app.Exists(selector) {
			t.Errorf("missing %s", selector)
		}
	}
	app.Screenshot("subscriptions-shared-date")
	app.Press("id:day-2027-01-06")
	app.Settle()
	if !app.Exists("text:读书会") || !app.Exists("text:00:00") || app.Exists("id:task-vip") {
		t.Fatal("selecting a custom subscription should isolate its local expiry date")
	}
}
