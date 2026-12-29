package main

import (
	"embed"
	"strings"
	"unicode/utf8"

	"github.com/nsgo-dev/nsgo/core"
)

// Simple Icons 13.21.0 (CC0), tinted locally. No subscription names leave the device.
//
//go:embed assets/subscriptions/*.svg
var serviceIcons embed.FS

func serviceMark(name string) *core.SVG {
	data, err := serviceIcons.ReadFile("assets/subscriptions/" + name + ".svg")
	if err != nil {
		panic(err)
	}
	return core.MustParseSVG(data)
}

type service struct {
	id, glyph         string
	mark              *core.SVG
	top, bottom, tint uint32
}

const customServiceID = "custom"

func customService(title string) service {
	initial, _ := utf8.DecodeRuneInString(strings.TrimSpace(title))
	return service{id: customServiceID, glyph: string(initial), top: 0x8974fa, bottom: 0x5241cb}
}

func (item task) tileStyle() service {
	if item.SubscriptionIcon == "" {
		top, bottom := categoryGradient(item.Category)
		return service{mark: categorySVG(item.Category), top: top, bottom: bottom, tint: 0xffffff}
	}
	if preset := serviceCatalog[item.SubscriptionIcon]; preset != nil {
		return preset.tile
	}
	return customService(item.Title)
}

func (s service) tile(size core.Points, tilt float32, opacity core.Opacity) core.View {
	var mark core.Node
	if s.mark == nil {
		mark = label(s.glyph, float32(size)*0.48, true, paper)
	} else {
		scale := core.Points(0.5)
		if s.id != "" {
			scale = 0.68
		}
		mark = iconNode(s.mark, size*scale, core.RGB(s.tint))
	}
	return core.View{
		Style: core.Style{
			Width: core.Pt(size), Height: core.Pt(size), CornerRadius: size * 0.3,
			AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter,
			Background: core.RGB(s.bottom), Opacity: opacity, Transform: core.Transform{Rotate: tilt},
			Gradients: []core.Gradient{{Kind: core.GradientLinear, Angle: 155, Stops: []core.ColorStop{
				{Color: core.RGB(s.top), At: core.Pct(0)}, {Color: core.RGB(s.bottom), At: core.Pct(100)},
			}}},
			Shadows: []core.BoxShadow{{Offset: core.Point{Y: 3}, Blur: 7, Color: core.RGBA(s.bottom, 0.24)}},
		},
		Children: []core.Node{mark},
	}
}
