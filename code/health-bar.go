package game

import (
	"game/code/constants/icon"
	"game/code/constants/sound"
	"game/code/constants/team"
	"pure-game-kit/packages/geometry"
	"pure-game-kit/packages/graphics"
	"pure-game-kit/packages/utility/color"
	"pure-game-kit/packages/utility/color/palette"
	"pure-game-kit/packages/utility/easing"
	"pure-game-kit/packages/utility/number"
	"pure-game-kit/packages/utility/text"
)

type HealthBar struct {
	Background, Fill, Damage, Label, Glory *graphics.Object

	Timer, Duration          float32
	LastValue                int
	Team                     team.Enum
	ToGlory, SubtractedGlory bool
	StartX, StartY           float32
}

func NewHealthBar(width float32, team team.Enum, offLane bool) *HealthBar {
	var height float32 = 6
	if offLane {
		height = 3
	}
	var bgr = graphics.NewShapeRectangle(0, 0, width, height, 0)
	var fill = graphics.NewShapeRectangle(0, 0, 0, 0, 0)
	var data = HealthBar{Team: team, Background: &bgr, Fill: &fill}
	bgr.Details.BorderSize, fill.Details.BorderSize = 0, 0

	if !offLane {
		var label = graphics.NewTextbox(0, 0, 50, 24, 0)
		label.Details.TextLineHeight, label.Details.FillColor = 6, 0
		label.Details.TextWeight, label.Details.TextSymbolGap = 0.15, 20
		label.Details.TextShadowColor, label.Details.TextShadowWeight = 0, 0
		label.Details.OutlineSize, label.Details.OutlineColor = 0.65, palette.Black
		label.Details.TextAlignX, label.Details.TextAlignY = 0.5, 0.5
		var glory, dmg = label, fill // copy
		glory.Details.TextLineHeight, glory.Details.OutlineSize = 10, 0.45
		glory.Height = 20

		data.Label, data.Glory, data.Damage = &label, &glory, &dmg
	}
	return &data
}

//=================================================================

func (hb *HealthBar) FadeOut(duration float32) {
	hb.Duration, hb.Timer = duration, duration
}
func (hb *HealthBar) MoveToGlory(duration float32) {
	if hb.ToGlory {
		return
	}
	hb.ToGlory = true
	hb.Duration, hb.Timer = duration, duration
	hb.StartX, hb.StartY = hb.Label.X, hb.Label.Y
	hb.Glory.Text = text.New(Tags[icon.Glory], -hb.LastValue)

	if hb.Team == team.Ally {
		PlaySound(sound.GloryAlly)
	} else {
		PlaySound(sound.GloryEnemy)
	}
}

func (hb *HealthBar) Update(target geometry.Shape, health, maxHealth int, mask geometry.Area) {
	if hb == nil {
		return
	}

	if maxHealth == 0 { // unit doesn't use health
		health, maxHealth = 1, 1
	}

	if hb.Timer > 0 {
		var alpha = uint8(number.Map(hb.Timer, hb.Duration, 0, 255, 0))
		hb.Timer -= DeltaTimeScaled()
		hb.Background.Details.Tint = color.RGBA(255, 255, 255, alpha)
		hb.Fill.Details.Tint = color.RGBA(255, 255, 255, alpha)
		hb.Damage.Details.Tint = color.RGBA(255, 255, 255, alpha)
		hb.Label.Details.Tint = color.RGBA(255, 255, 255, alpha)
	} else if hb.Timer < 0 {
		if hb.ToGlory && !hb.SubtractedGlory {
			hb.SubtractedGlory = true
			Bases[1-hb.Team].Glory -= hb.LastValue
		}
		return
	}

	var border float32 = 2
	hb.Background.X, hb.Background.Y = target.X, target.Y-target.Height/2-4

	hb.Fill.Width = number.Map(float32(max(health, 0)), 0, float32(maxHealth), 0, hb.Background.Width-border)
	hb.Fill.Height = hb.Background.Height - border
	hb.Fill.X, hb.Fill.Y = hb.Background.X-hb.Background.Width/2+hb.Fill.Width/2+border/2, hb.Background.Y
	hb.Fill.Details.FillColor = teamColors[hb.Team]

	hb.Background.Details.FillColor = color.Darken(teamColors[hb.Team], 0.9)
	hb.Background.Mask, hb.Fill.Mask = mask, mask
	View.DrawObject(hb.Background)

	if hb.Damage != nil {
		const dmgSpeed = 0.4
		hb.Damage.Width += (hb.Fill.Width - hb.Damage.Width) * float32(1.0-number.Power(0.01, dmgSpeed*DeltaTimeScaled()))
		if number.Absolute(hb.Fill.Width-hb.Damage.Width) < 0.1 {
			hb.Damage.Width = hb.Fill.Width
		}
		hb.Damage.Height = hb.Fill.Height
		hb.Damage.X, hb.Damage.Y = hb.Background.X-hb.Background.Width/2+hb.Damage.Width/2+border/2, hb.Background.Y

		if hb.Team == team.Ally {
			hb.Damage.Details.FillColor = palette.Red
		} else {
			hb.Damage.Details.FillColor = palette.Orange
		}
		hb.Damage.Mask = mask
		View.DrawObject(hb.Damage)
	}

	View.DrawObject(hb.Fill)

	if hb.Label != nil {
		hb.Label.X, hb.Label.Y = hb.Background.X, hb.Background.Y
		if hb.LastValue != health {
			hb.Label.Text = text.New(health)
		}
		hb.LastValue = health
		hb.Label.Mask = mask
		View.DrawObject(hb.Label)
	}

	if hb.ToGlory {
		var progress = number.Limit(number.Map(hb.Timer, hb.Duration, 0, 0, 1), 0, 1)
		var targetX, targetY = View.PointFromView(SceneHUD.View, SceneHUD.TeamGlory[1-hb.Team].X, SceneHUD.TeamGlory[1-hb.Team].Y)
		hb.Glory.X = number.Map(easing.CircOut(progress), 0, 1, hb.StartX, targetX)
		hb.Glory.Y = number.Map(easing.CubicIn(progress), 0, 1, hb.StartY, targetY)
		hb.Glory.Details.Tint = teamColors[hb.Team]

		const riseEnd, fallStart = 0.5, 0.75
		if progress < riseEnd { // smooth rise in
			var t = number.Map(progress, 0, riseEnd, 0, 1)
			var alpha = byte(number.Map(easing.CubicOut(t), 0, 1, 0, 255))
			var r, g, b, _ = color.Channels(hb.Glory.Details.Tint)
			hb.Glory.Details.TextLineHeight = number.Map(easing.CubicOut(t), 0, 1, 4, 16)
			hb.Glory.Details.Tint = color.RGBA(r, g, b, alpha)
		} else if progress < fallStart { // breathing hang
			var t = number.Map(progress, riseEnd, fallStart, 0, 1)
			var microFloat = number.Sine(t*3.14159) * 2.0 // adds pulsing 16 -> 18 -> 16...
			hb.Glory.Details.TextLineHeight = 16 + microFloat

		} else { // faster fall
			var t = number.Map(progress, fallStart, 1, 0, 1)
			var alpha = byte(number.Map(easing.CubicIn(t), 0, 1, 255, 0))
			var r, g, b, _ = color.Channels(hb.Glory.Details.Tint)
			hb.Glory.Details.TextLineHeight = number.Map(easing.CubicIn(t), 0, 1, 16, 12)
			hb.Glory.Details.Tint = color.RGBA(r, g, b, alpha)
		}

		View.DrawObject(hb.Glory)
	}
}
