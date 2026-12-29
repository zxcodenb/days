package main

import (
	"time"

	"github.com/nsgo-dev/nsgo/core"
)

type expirySchedule struct {
	start  time.Time
	months int
}

func (s expirySchedule) end() time.Time {
	year, month, day := s.start.Date()
	loc := s.start.Location()
	target := time.Date(year, month+time.Month(s.months), 1, 12, 0, 0, 0, loc)
	year, month, _ = target.Date()
	lastDay := time.Date(year, month+1, 0, 12, 0, 0, 0, loc).Day()
	return time.Date(year, month, min(day, lastDay), s.start.Hour(), s.start.Minute(), s.start.Second(), s.start.Nanosecond(), loc)
}

var expiryOptions = []option[int]{{0, "自定义日期"}, {1, "1 个月"}, {3, "3 个月"}, {12, "1 年"}}

func subscriptionExpiryFields(cx *core.Scope, draft *editorState) core.Node {
	months := core.NewMemo(cx, func() int { return draft.Expiry.Get().months })
	return core.View{
		Style: core.Style{Direction: core.Column, Gap: 12},
		Children: []core.Node{
			fieldLabel("到期方式"),
			core.Dynamic(func(*core.Scope) core.Node {
				return choiceButtons(expiryOptions, months.Get(), func(value int) {
					schedule := draft.Expiry.Get()
					if value == 0 && schedule.months != 0 {
						draft.Date.Set(schedule.end())
					}
					schedule.months = value
					draft.Expiry.Set(schedule)
				})
			}),
			core.Dynamic(func(*core.Scope) core.Node {
				if months.Get() == 0 {
					return core.View{Style: core.Style{Gap: 12}, Children: []core.Node{
						fieldLabel("到期时间"),
						editorDatePicker("task-date", "到期时间", draft.Date.Get, draft.Date.Set),
					}}
				}
				start := editorDatePicker("subscription-start", "开通时间", func() time.Time { return draft.Expiry.Get().start }, func(value time.Time) {
					schedule := draft.Expiry.Get()
					schedule.start = value
					draft.Expiry.Set(schedule)
				})
				return core.View{Style: core.Style{Gap: 12}, Children: []core.Node{
					fieldLabel("开通时间"), start,
					core.View{
						Style: core.Style{Gap: 4, Padding: core.Symmetric(10, 14), Background: core.RGBA(0x356bf2, 0.08), CornerRadius: 14},
						Children: []core.Node{
							fieldLabel("自动计算的到期时间"),
							core.Text{
								TestID:      "subscription-expiry-preview",
								ContentFunc: func() string { return draft.Expiry.Get().end().Format(editorDateFormat) },
								Style:       core.Style{FontSize: 15, FontWeight: core.FontWeightSemibold, Color: ink, FontVariant: core.FontTabularNums},
							},
						},
					},
				}}
			}),
		},
	}
}
