package game

import (
	"game/code/constants/base"
	"game/code/constants/effect"
	e "game/code/constants/effect"
	"game/code/constants/icon"
	"game/code/constants/lane"
	"game/code/constants/pickup"
	"game/code/constants/popup"
	"game/code/constants/role"
	"game/code/constants/screen"
	"game/code/constants/sound"
	"game/code/constants/state"
	"game/code/constants/team"
	"game/code/constants/zone"
	"pure-game-kit/packages/assets"
	"pure-game-kit/packages/geometry"
	"pure-game-kit/packages/graphics"
	"pure-game-kit/packages/gui"
	"pure-game-kit/packages/input/mouse"
	"pure-game-kit/packages/input/mouse/button"
	"pure-game-kit/packages/input/mouse/cursor"
	"pure-game-kit/packages/utility/collection"
	"pure-game-kit/packages/utility/color"
	"pure-game-kit/packages/utility/color/palette"
	"pure-game-kit/packages/utility/easing"
	"pure-game-kit/packages/utility/number"
	"pure-game-kit/packages/utility/point"
	"pure-game-kit/packages/utility/text"
)

type HUD struct {
	View                             *graphics.View
	Top, ZoneInfo, Coins, UnitsPanel *graphics.Object
	TeamGlory                        [team.COUNT]*graphics.Object

	HoverHighlight *graphics.Object

	Pickups         []*Pickup // only 4 slots are for the UI pickups, rest of the slots are for coins (during animation, not UI)
	PickupsCarrying int

	SummonIndex              int
	SummonDragX, SummonDragY float32
}

var TooltipLabel *graphics.Object
var TooltipTexts [9]text.Dynamic
var CoinsText text.Dynamic

func NewHUD() *HUD {
	TooltipLabel = new(graphics.NewTextbox(0, 0, 100, 100, 0))
	TooltipLabel.Details.FillColor, TooltipLabel.Details.TextLineHeight = 0, 10
	TooltipLabel.Details.TextLineGap = -30
	TooltipLabel.Details.TextAlignX, TooltipLabel.Details.TextAlignY = 0.5, 0.5

	var top = graphics.NewSprite(0, 0, 1, GUI.Crops("hud-top")[0])
	var highlightNinePatch = assets.LoadImage9Patch(GUI.Crops("highlight")[0], 4, 4, 4, 4)
	var highlight = graphics.NewSprite(0, 0, 1, highlightNinePatch)
	var unitsPanel = graphics.NewSprite(0, 0, 1, PanelId)
	unitsPanel.Width, unitsPanel.Height = TileSize*5.5, TileSize*3

	var label = graphics.NewTextbox(0, 0, TileSize+6, TileSize/2+2, 0)
	label.Details.FillColor, label.Details.TextLineHeight = 0, 14
	label.Details.TextAlignX, label.Details.TextAlignY = 0.5, 0.5
	label.Details.TextShadowColor, label.Details.TextShadowWeight = 0, 0
	label.Details.OutlineSize, label.Details.OutlineColor = 0.4, palette.Black

	var coins = label
	coins.Details.TextLineHeight, coins.Details.Tint = 10, palette.White
	coins.Text, coins.Height = Tags[icon.Coins]+"0", coins.Height-8

	var info = label
	info.Width, info.Details.TextLineHeight = TileSize*8.5, 8
	info.Details.TextSymbolGap, info.Details.TextColor = 10, palette.Gold

	return &HUD{
		View: new(graphics.NewView(1)), ZoneInfo: &info, Top: &top,
		TeamGlory: [team.COUNT]*graphics.Object{new(label), new(label)}, Coins: &coins, UnitsPanel: &unitsPanel,
		HoverHighlight: &highlight, SummonIndex: -1,
	}
}

//=================================================================

func (h *HUD) UnitIconPosition(index int) (x, y float32) {
	var width, height = float32(TileSize) + 7, float32(TileSize) + 7
	var offX, offY float32 = width/2 - width*2, height/2 - height
	var i, j = index / 4, index % 4

	if Screen == screen.StoryMap {
		width, height = width-3, height-3
		offX, offY = offX-TileSize*6.25, offY-TileSize*3.45
		return float32(j)*width + offX, float32(i)*height + offY
	}
	return h.UnitsPanel.X + float32(j)*width + offX, h.UnitsPanel.Y + float32(i)*height + offY
}
func (h *HUD) PickupSlotPosition(slot int) (x, y float32) {
	if Screen == screen.Scene {
		switch slot {
		case 0:
			return h.Coins.X - 45, h.Coins.Y + 5
		case 1:
			return h.Coins.X - 28, h.Coins.Y + 3
		case 2:
			return h.Coins.X + 28, h.Coins.Y + 3
		case 3:
			return h.Coins.X + 45, h.Coins.Y + 5
		}
	}
	switch slot {
	case 0:
		return h.Coins.X - 30, h.Coins.Y + 25
	case 1:
		return h.Coins.X - 10, h.Coins.Y + 25
	case 2:
		return h.Coins.X + 10, h.Coins.Y + 25
	case 3:
		return h.Coins.X + 30, h.Coins.Y + 25
	}
	return number.NaN(), number.NaN()
}
func (h *HUD) FreePickupSlot() int {
	var freeSlot = 0
	for _, p := range h.Pickups {
		if p.Kind != pickup.Coin && p.SlotUI == freeSlot {
			freeSlot = p.SlotUI + 1
		}
	}
	if freeSlot >= 4 {
		return -1
	}
	return freeSlot
}

func (h *HUD) UpdateBack() {
	var tx, ty = h.View.PointFromEdge(0.5, 0)
	if Screen == screen.Scene {
		h.UnitsPanel.Y = ty + h.Top.Height + h.UnitsPanel.Height/2 - TileSize - 2
		h.View.DrawObject(h.UnitsPanel)
	}

	var lastSummonIndex = h.SummonIndex
	if Popup == popup.NONE && mouse.IsAnyButtonJustPressed() {
		h.SummonIndex = -1
	}

	h.drawBenchUnits(lastSummonIndex)

	if Screen == screen.Scene {
		h.Top.X, h.Top.Y = tx, ty+h.Top.Height/2
		h.View.DrawObject(h.Top)

		h.ZoneInfo.Text = CurrentZone.Info
		h.ZoneInfo.X, h.ZoneInfo.Y = h.Top.X, h.Top.Y-TileSize+4.5
		h.View.DrawObject(h.ZoneInfo)
	}

	iterateRemovable(&h.Pickups, func(p *Pickup) {
		p.Update()

		if Popup == popup.NONE && p != nil && p.Kind != pickup.Coin && p.ContainsPoint(h.View.MousePosition()) {
			p.DrawTooltip(true)

			if Screen == screen.Scene {
				mouse.SetCursor(cursor.Hand)
				if mouse.IsAnyButtonJustPressed() && p.Effect != nil {
					p.Effect()
				}
			}
		}
	})

	h.trySummon(lastSummonIndex)
}
func (h *HUD) UpdateFront() {
	if Popup != popup.NONE {
		return
	}

	if h.SummonIndex < 0 {
		var unitHovered = false
		for _, u := range Units {
			if u != nil && u.Hitbox(TileSize/3).ContainsPoint(View.MousePosition()) {
				mouse.SetCursor(cursor.Hand)
				u.DrawTooltip(h.ShapeToUI(u.Hitbox(TileSize/3)), false)
				unitHovered = true

				if mouse.IsAnyButtonJustPressed() {
					PinnedUnit = u
				}
				break
			}
		}
		if !unitHovered && CurrentZone.Kind != zone.Field {
			for _, p := range Pickups {
				if p != nil && p.ContainsPoint(View.MousePosition()) {
					p.DrawTooltip(false)
				}
			}
		}
		if PinnedUnit != nil {
			PinnedUnit.DrawTooltip(h.ShapeToUI(PinnedUnit.Hitbox(TileSize/3)), false)
		}
	}
}

func (h *HUD) Highlight(view *graphics.View, shape geometry.Shape, color uint) {
	if Popup != popup.NONE {
		return
	}
	shape.Width, shape.Height, shape.Roundness = shape.Width+2, shape.Height+2, 0
	h.HoverHighlight.Shape = shape
	h.HoverHighlight.Details.Tint = color
	view.DrawObject(h.HoverHighlight)
}

func (h *HUD) DrawPath(view *graphics.View, fromX, fromY, toX, toY float32) {
	const size = 4.0
	var count float32 = point.DistanceToPoint(fromX, fromY, toX, toY) / 15
	for i := 1; i < int(count+2); i++ {
		var x1 = number.Map(easing.Linear(float32(i-1)/count), 0, 1, fromX, toX)
		var y1 = number.Map(easing.QuadIn(float32(i-1)/count), 0, 1, fromY, toY)
		var x2 = number.Map(easing.Linear(float32(i)/count), 0, 1, fromX, toX)
		var y2 = number.Map(easing.QuadIn(float32(i)/count), 0, 1, fromY, toY)
		if i == int(count+1) {
			x2, y2 = toX, toY
		}
		var line = geometry.NewLine(x1, y1, x2, y2, 1)
		var width = max(size, line.Width-size)
		view.DrawShape(line.X, line.Y, width, size, line.Angle, 1, palette.Black, geometry.Area{})
		view.DrawShape(line.X, line.Y, width-2, size-2, line.Angle, 1, palette.White, geometry.Area{})
	}
}
func (h *HUD) ShapeToUI(gameShape geometry.Shape) geometry.Shape {
	var scale = View.Zoom / SceneHUD.View.Zoom
	var x, y = View.PointToView(SceneHUD.View, gameShape.X, gameShape.Y)
	return geometry.NewRectangle(x, y, gameShape.Width*scale, gameShape.Height*scale, gameShape.Angle)
}

func (h *HUD) DrawTooltip(shape geometry.Shape, text string, icon assets.ImageId) {
	if Popup != popup.NONE {
		return
	}
	const width, height = 80.0, TileSize + 6
	var col, noMask = palette.White, geometry.Area{}
	var x, y = shape.X, shape.Y + shape.Height/2 + height/2

	h.Highlight(h.View, shape, palette.White)
	h.View.DrawImage(x, y, width, height, 0, PanelId, col, noMask)
	h.View.DrawImage(x+width/2-TileSize/2-6, y, -TileSize, TileSize, 0, icon, col, noMask)

	TooltipLabel.Shape = geometry.NewRectangle(x-width/4+4, y, width/2, height, 0)
	TooltipLabel.Details.TextAlignX, TooltipLabel.Details.TextAlignY = 0.5, 0.5
	TooltipLabel.Text = text
	SceneHUD.View.DrawObject(TooltipLabel)
}

//=================================================================

func (u *Unit) DrawTooltip(shape geometry.Shape, bench bool) {
	if Popup != popup.NONE {
		return
	}
	var tsz float32 = TileSize
	var col, noMask = palette.White, geometry.Area{}
	const width, height, effWidth = 130.0, 94.0, 105.0
	var extraWidth float32
	var x, y = shape.X, shape.Y - shape.Height/2 - height/2 - 14
	if bench && Screen == screen.Scene {
		x, y = 0, SceneHUD.UnitsPanel.Y+SceneHUD.UnitsPanel.Height/2+height/2
	} else if Screen == screen.StoryMap {
		x, y = shape.X, -TileSize*1
	}

	if len(u.Effects) > 0 {
		extraWidth = effWidth
		x += effWidth / 2
	}

	var area = geometry.NewArea(x, y, width+extraWidth, height).Inside(SceneHUD.View.Bounds())
	if Screen == screen.Scene && Story > 100 {
		area = area.Outside(SceneHUD.UnitsPanel.Shape.Bounds(), true, false)
		area = area.Outside(SceneHUD.TeamGlory[team.Ally].Shape.Bounds(), true, false)
		area = area.Outside(SceneHUD.TeamGlory[team.Enemy].Shape.Bounds(), true, false)
	}
	x, y = area.X, area.Y

	TooltipLabel.Details.TextAlignX, TooltipLabel.Details.TextAlignY = 0, 0
	if len(u.Effects) > 0 {
		x -= effWidth / 2
		var effHeight, effX = float32(len(u.Effects))*9 + 12, x + width/2 + effWidth/2 - 6
		SceneHUD.View.DrawImage(effX, y-height/2+effHeight/2, effWidth, effHeight, 0, PanelId, col, noMask)
		TooltipLabel.Shape = geometry.NewRectangle(x+width/2+effWidth/2+2, y+6, effWidth, height, 0)
		TooltipLabel.Details.TextLineHeight = 8
		TooltipTexts[0].Set()

		for _, k := range u.EffectsKeysSorted {
			TooltipLabel.Text = TooltipTexts[0].Append(u.Effects[effect.Enum(k)].EffectInfo)
			var eff = u.TimerIconEffect(e.Enum(k))
			if eff != "" {
				TooltipTexts[0].Append(" ", eff)
			}
			TooltipLabel.Text = TooltipTexts[0].Append("\n")
		}
		SceneHUD.View.DrawObject(TooltipLabel)
	}

	SceneHUD.Highlight(SceneHUD.View, shape, palette.White)
	SceneHUD.View.DrawImage(x, y, width, height, 0, PanelId, col, noMask)
	SceneHUD.View.DrawShape(x, y+height/2-tsz/2, width-10, 20, 0, 0, color.RGB(61, 37, 59), noMask)

	var char = Characters[u.Character]
	SceneHUD.View.DrawImage(x+width/2-tsz/2-6, y-height/2+tsz/2+6, tsz, tsz, 0, SlotId, col, noMask)
	SceneHUD.View.DrawImage(x+width/2-tsz/2-6, y-height/2+tsz/2+6, -tsz, tsz, 0, char.Icon, col, noMask)

	TooltipTexts[1].Set()
	if Story > STORY_STATS {
		if !u.IsOffLaner() {
			if u.Values.MaxHealth > 0 {
				if !u.IsSummoned() || u.Health == u.Values.MaxHealth {
					TooltipTexts[1].Append("🌗🟩", Tags[icon.Health], u.Values.MaxHealth, " health\n")
				} else if u.IsSummoned() {
					TooltipTexts[1].Append("🌗🟩", Tags[icon.Health], max(u.Health, 0), "/", u.Values.MaxHealth, " health\n")
				}
			}
		}
		if u.Values.MoveSpeed > 0 {
			TooltipTexts[1].Append("🌗🟨", Tags[icon.Speed], u.Values.MoveSpeed, " speed\n")
		}
		if u.Values.ActPoints > 0 {
			var iconStr = Tags[char.RoleIcon]
			if u.Values.Role == role.Fighter || u.Values.Role == role.Backliner {
				iconStr = Tags[icon.Wound]
			}

			if u.Values.Role == role.Collector && u.IsSummoned() {
				var name = char.ActPointsName
				TooltipTexts[1].Append("🟧", iconStr, len(u.Carrying), "/", u.Values.ActPoints, " ", name, "\n")
			} else {
				TooltipTexts[1].Append("🟧", iconStr, u.Values.ActPoints, " ", char.ActPointsName, "\n")
			}
		}
		if u.Values.ActRange > 0 {
			TooltipTexts[1].Append("🌗🟧", Tags[icon.Range], u.Values.ActRange, " range\n")
		}
		if u.Values.ActTimer > 0 {
			// u.IsAbleToAct() will not show correct time when disabled, so custom check below
			var canAct = number.IsNaN(u.ActTimer) || u.ActTimer < 0 || u.ActTimer > u.Values.ActTimer
			if !u.IsSummoned() || canAct || u.State == state.Decaying {
				TooltipTexts[1].Append("🌖🟪", Tags[icon.Hourglass], number.Round(u.Values.ActTimer, 1), "s rest\n")
			} else if u.IsSummoned() {
				TooltipTexts[1].Append("🌖🟪", Tags[icon.Hourglass], max(number.Round(u.ActTimer, 1), 0), "/",
					number.Round(u.Values.ActTimer, 1), "s rest\n")
			}
		}
		if u.Values.ReviveTimer > 0 {
			var term = "revive"
			if u.Health > 0 && u.State == state.Decaying {
				term = "return"
			}
			if !u.IsSummoned() || u.State != state.Decaying {
				TooltipTexts[1].Append("🌗🟦", Tags[icon.Revive], number.Round(u.Values.ReviveTimer, 1), "s ", term, "\n")
			} else if u.Values.ReviveTimer > 0 && u.State == state.Decaying && u.HurtTimer > -u.Values.ReviveTimer {
				TooltipTexts[1].Append("🌗🟦", Tags[icon.Revive], max(number.Round(u.Values.ReviveTimer+u.HurtTimer, 1), 0), "/",
					number.Round(char.Values.ReviveTimer, 1), "s ", term, "\n")
			}
		}

	}
	TooltipLabel.Shape = geometry.NewRectangle(x, y+6, width-14, height, 0)
	TooltipLabel.Details.TextAlignX, TooltipLabel.Details.TextLineHeight = 0, 10
	TooltipLabel.Text = TooltipTexts[1].Get()
	SceneHUD.View.DrawObject(TooltipLabel)

	TooltipLabel.Text = TooltipTexts[2].Set("\n\n\n\n\n\n⬜", char.Info)
	SceneHUD.View.DrawObject(TooltipLabel)

	TooltipLabel.Details.TextAlignX = 1
	TooltipLabel.Text = TooltipTexts[3].Set("\n\n\n", u.Values.Name, "\n", Tags[char.RoleIcon], char.RoleName)
	SceneHUD.View.DrawObject(TooltipLabel)

	if PinnedUnit == u {
		var pin = GUI.Crops("icons-text")[icon.Locked]
		var sz float32 = TileSize / 2
		SceneHUD.View.DrawImage(x-width/2+3, y-height/2+3, sz*0.8, sz*0.8, 0, pin, palette.White, geometry.Area{})
	}
}
func (p *Pickup) DrawTooltip(bench bool) {
	if Popup != popup.NONE {
		return
	}
	const width, height = 140.0, TileSize + 12
	var shape = SceneHUD.ShapeToUI(p.Object.Shape)
	var col, noMask = palette.White, geometry.Area{}
	var icon = GUI.Crops("icons-pickup")[p.Kind]
	var x, y = shape.X, shape.Y - shape.Height/2 - height/2
	if bench {
		shape = p.Object.Shape
		x, y = shape.X, shape.Y+shape.Height/2+height/2
	}
	var area = geometry.NewArea(x, y, width, height).Inside(SceneHUD.View.Bounds())
	x, y = area.X, area.Y

	SceneHUD.Highlight(SceneHUD.View, shape, palette.White)
	SceneHUD.View.DrawImage(x, y, width, height, 0, PanelId, col, noMask)
	SceneHUD.View.DrawImage(x+width/2-TileSize/2-6, y, -TileSize, TileSize, 0, icon, col, noMask)

	TooltipLabel.Shape = geometry.NewRectangle(x-TileSize/2, y, width-TileSize-12, height-12, 0)
	TooltipLabel.Text = p.Description
	TooltipLabel.Details.TextAlignX, TooltipLabel.Details.TextAlignY = 0.5, 0.5
	SceneHUD.View.DrawObject(TooltipLabel)
}

// private ========================================================

func (h *HUD) drawBenchUnits(lastSummonIndex int) {
	var noMask geometry.Area
	var drop = h.SummonIndex >= 0 && mouse.IsButtonJustReleased(button.Left) && Popup == popup.NONE
	var click = mouse.IsButtonJustPressed(button.Left) && Popup == popup.NONE
	var sz float32 = TileSize
	var hoveredUnit *Unit
	var hoveredShape geometry.Shape

	for index, unit := range Player.Units {
		var x, y = h.UnitIconPosition(index)
		var benchUnitShape = geometry.NewRoundedRectangle(x, y, sz, sz, 0, 0)
		var hovered = benchUnitShape.ContainsPoint(h.View.MousePosition())
		h.View.DrawImage(x, y, sz, sz, 0, SlotId, palette.White, noMask)

		if hovered && lastSummonIndex >= 0 && index != lastSummonIndex {
			h.Highlight(h.View, benchUnitShape, palette.White)

			if click || drop {
				collection.Swap(Player.Units, lastSummonIndex, index)
				h.SummonIndex = -1
			}
		}
		if unit == nil {
			continue
		}

		var iSz = sz / 2.5
		var icons = GUI.Crops("icons-text")
		var tint = palette.White
		var roleIcon = icons[Characters[unit.Character].RoleIcon]
		if index == h.SummonIndex {
			tint = color.RGBA(255, 255, 255, 127)
		}
		h.View.DrawImage(x, y, sz, sz, 0, Characters[unit.Character].Icon, tint, noMask)
		h.View.DrawImage(x-sz/2+iSz/2, y-sz/2+iSz/2, iSz, iSz, 0, roleIcon, tint, noMask)
		if unit.State == state.Decaying {
			var timerWidth = number.Map(unit.HurtTimer, 0, -unit.Values.ReviveTimer, sz-2, 0)
			var icon, col = icon.Revive, color.RGB(102, 102, 255)

			h.View.DrawShape(x, y, sz, sz, 0, 0, color.RGBA(0, 0, 0, 150), noMask)
			h.View.DrawImage(x-sz/2+iSz/2, y+sz/2-iSz/2, iSz, iSz, 0, icons[icon], col, noMask)
			h.View.DrawShape(x-sz/2+sz/2, y+sz/2+2, sz, 3, 0, 0, palette.Black, noMask)
			h.View.DrawShape(x+timerWidth/2-sz/2+1, y+sz/2+2, timerWidth, 1, 0, 0, col, noMask)
		} else if unit.IsSummoned() {
			var hp, maxHp = float32(max(unit.Health, 0)), float32(unit.Values.MaxHealth)
			if unit.Values.MaxHealth == 0 { // unit doesn't use health
				hp, maxHp = 1, 1
			}
			var hpWidth = number.Map(hp, 0, maxHp, 0, sz-2)
			var curIcon, col = icon.Health, palette.Green
			if hp == 0 {
				curIcon, col = icon.Skull, palette.Red
			}
			h.View.DrawShape(x, y, sz, sz, 0, 0, color.RGBA(0, 0, 0, 150), noMask)
			h.View.DrawImage(x-sz/2+iSz/2, y+sz/2-iSz/2, iSz, iSz, 0, icons[curIcon], col, noMask)
			h.View.DrawShape(x-sz/2+sz/2, y+sz/2+2, sz, 3, 0, 0, palette.Black, noMask)
			h.View.DrawShape(x+hpWidth/2-sz/2+1, y+sz/2+2, hpWidth, 1, 0, 0, col, noMask)
		} else if hovered && click && lastSummonIndex < 0 {
			h.SummonIndex = index
			h.SummonDragX, h.SummonDragY = h.View.PointToView(View, x, y)
		}

		if benchUnitShape.ContainsPoint(h.View.MousePosition()) {
			hoveredUnit = unit
			hoveredShape = benchUnitShape
		}
		if h.SummonIndex == index {
			h.Highlight(h.View, benchUnitShape, palette.White)
		}

		if h.SummonIndex < 0 {
			if unit.IsSummoned() && hovered {
				var hb = unit.Hitbox(TileSize / 3)
				h.Highlight(View, geometry.NewRectangle(hb.X, hb.Y, hb.Width, hb.Height, 0), palette.White)
			} else if unit.IsSummoned() && unit.Hitbox(TileSize/3).ContainsPoint(View.MousePosition()) {
				h.Highlight(h.View, benchUnitShape, palette.White)
			}
		}
	}

	if hoveredUnit != nil {
		mouse.SetCursor(cursor.Hand)
		if hoveredUnit.State == state.Decaying || hoveredUnit.IsSummoned() {
			mouse.SetCursor(cursor.Arrow)
		}
		hoveredUnit.DrawTooltip(hoveredShape, true)
	}
}
func (h *HUD) trySummon(lastSummonIndex int) {
	if lastSummonIndex < 0 || Popup != popup.NONE {
		return
	}

	var unit = Player.Units[lastSummonIndex]
	if unit == nil {
		return
	}

	var unitX, unitY = h.UnitIconPosition(lastSummonIndex)
	var mx, my = h.View.MousePosition()
	mx, my = h.View.PointToView(View, mx, my)
	unitX, unitY = h.View.PointToView(View, unitX, unitY)

	mouse.SetCursor(cursor.Move)

	var targetX, targetY = mx, my
	var summon, hoverShape geometry.Shape
	var drop, click = mouse.IsButtonJustReleased(button.Left), mouse.IsButtonJustPressed(button.Left)
	var smallestDist = number.Infinity()
	var atLane lane.Enum
	var allowedSummon = Story >= STORY_TUTORIAL_END || !unit.TutorialForbidSummon

	if allowedSummon {
		for i, e := range Bases[team.Ally].Entrances {
			var story1 = (i == 0 || i == 2) && (Story == STORY_BOWYER || Story == STORY_SUMMON || Story == STORY_COOK || Story == STORY_KID)
			var story2 = (i == 1 || i == 2) && Story == STORY_SMITH
			if story1 || story2 {
				continue
			}

			summon = e.SummonIndicator()
			var dist = point.DistanceToPoint(summon.X, summon.Y, mx, my)
			if dist < smallestDist && dist < TileSize*1.5 {
				smallestDist = dist
				hoverShape = summon
				atLane = e.Lane
			}
			View.DrawShape(summon.X, summon.Y, summon.Width, summon.Height, 0, 0, color.RGBA(0, 255, 0, 80), geometry.Area{})
			h.Highlight(View, summon, palette.Green)
		}

		var from, to = int(lane.Garrison3 + lane.Enum(Bases[team.Ally].Garrison)), int(lane.Garrison1)
		var takenGarrisons = make([]lane.Enum, 0, 8)
		for _, pu := range Player.Units {
			if pu != nil && pu.IsSummoned() && pu.IsGarrisoner() && pu.IsAlive() {
				takenGarrisons = append(takenGarrisons, pu.Lane)
			}
		}
		if unit.Values.ActRange > 2 && Bases[team.Ally].Kind >= base.Fort && unit.Values.Role == role.Backliner {
			var garrisonsFull = len(takenGarrisons) == 6
			var garrisonX, garrisonY = PointAtCell(0.5, 4)
			var shape = geometry.NewRectangle(garrisonX, garrisonY, summon.Width, summon.Height, 0)

			var dist = point.DistanceToPoint(shape.X, shape.Y, mx, my)
			if !garrisonsFull && dist < smallestDist && dist < TileSize*1.5 {
				smallestDist = dist
				hoverShape = shape
				atLane = lane.Garrison1

				for i := from; i >= to; i-- {
					if !collection.Contains(takenGarrisons, lane.Enum(i)) {
						atLane = lane.Enum(i)
						break
					}
				}
			}

			var garrColBg = color.RGBA(0, 255, 0, 80)
			var garrCol = palette.Green
			if garrisonsFull {
				garrColBg = color.RGBA(255, 0, 0, 80)
				garrCol = palette.Red
			}
			View.DrawShape(shape.X, shape.Y, shape.Width, shape.Height, 0, 0, garrColBg, geometry.Area{})
			h.Highlight(View, shape, garrCol)
		}

		if hoverShape != (geometry.Shape{}) {
			h.Highlight(View, hoverShape, palette.White)
			targetX, targetY = hoverShape.X, hoverShape.Y

			if click || drop {
				h.SummonIndex = -1
				Units = append(Units, unit)
				unit.Lane = atLane

				switch unit.Values.Role {
				case role.Griefer, role.Supplier, role.Collector:
					unit.Lane++
				}
				unit.PrepareSpawn()
				PlaySound(sound.Whistle)
			}
		}
	}

	h.SummonDragX, h.SummonDragY = point.MoveToPointSmooth(h.SummonDragX, h.SummonDragY, targetX, targetY, 25*DeltaTimeScaled())

	h.DrawPath(View, unitX, unitY, h.SummonDragX, h.SummonDragY)
	var icon = Characters[unit.Character].Icon
	View.DrawImage(h.SummonDragX, h.SummonDragY, summon.Width, summon.Height, 0, icon, palette.White, geometry.Area{})
}

func (h *HUD) UpdateScore() {
	var icons = GUI.Crops("icons-hud")
	var ally, enemy = h.TeamGlory[team.Ally], h.TeamGlory[team.Enemy]
	ally.X, ally.Y = h.Top.X-TileSize*3.5, h.Top.Y-6
	enemy.X, enemy.Y = h.Top.X+TileSize*3.5, h.Top.Y-6

	for _, b := range Bases {
		if b.Team == team.Ally && Player.CoinsJustChanged() {
			SceneHUD.Coins.Text = text.New(Player.Coins)
		}

		if b.Glory != b.LastGlory {
			SceneHUD.TeamGlory[b.Team].Text = text.New(Tags[icon.Glory], b.Glory)
			b.LastGlory = b.Glory
		}
	}

	switch Screen {
	case screen.Scene:
		h.View.DrawObject(ally)
		if ally.ContainsPoint(h.View.MousePosition()) {
			h.DrawTooltip(ally.Shape, TooltipTexts[0].Set("🟩Your\n⬜", Tags[icon.Glory], "Glory"), icons[1])
		}

		h.View.DrawObject(enemy)
		if enemy.ContainsPoint(h.View.MousePosition()) {
			h.DrawTooltip(enemy.Shape, TooltipTexts[0].Set("🟥Enemy\n⬜", Tags[icon.Glory], "Glory"), icons[1])
		}

		h.Coins.X, h.Coins.Y = h.Top.X, h.Top.Y-9
	case screen.StoryMap:
		var area = gui.AreaHUD(0, 0, h.Coins.Width, h.Coins.Height)
		h.Coins.X, h.Coins.Y = area.X+TileSize*5.65, area.Y+TileSize*0.8
	}

	h.Coins.Text = CoinsText.Set(Tags[icon.Coins], Player.Coins)
	h.View.DrawObject(h.Coins)
	if h.Coins.ContainsPoint(h.View.MousePosition()) {
		h.DrawTooltip(h.Coins.Shape, TooltipTexts[0].Set("🟩Your\n🟨", Tags[icon.Coins], "Coins"), icons[0])
	}
}
