package game

import (
	char "game/code/constants/character"
	"game/code/constants/pickup"
	"game/code/constants/state"
	"game/code/constants/team"
	"game/code/constants/zone"
	"pure-game-kit/packages/execution/condition"
	"pure-game-kit/packages/geometry"
	"pure-game-kit/packages/input/keyboard"
	"pure-game-kit/packages/input/keyboard/key"
	"pure-game-kit/packages/utility/color"
	"pure-game-kit/packages/utility/color/palette"
	"pure-game-kit/packages/utility/number"
	"pure-game-kit/packages/utility/text"
)

type Debug uint8

const DebugOff, DebugGame, DebugProfile = 0, 1, 2

var DebugMode Debug

var DebugUnitColor = color.TagRGBA("rgba(0, 255, 0, 0.3)")
var DebugHitboxColor = color.TagRGBA("rgba(255, 0, 0, 0.4)")
var DebugGridColor = color.TagRGBA("rgba(0, 0, 0, 0.2)")
var DebugCollisionColor = color.TagRGBA("rgba(0, 255, 255, 0.3)")

var DebugHoveredUnit *Unit

func UpdateDebug() {
	if keyboard.IsKeyJustPressed(key.F3) {
		DebugMode = number.Wrap(DebugMode+1, 0, 3)
	}

	if keyboard.IsKeyJustPressed(key.T) { // skip tutorial on map
		ProgressOnMap()
		storySetPanel("", 0, 0, 0, 0)
		Story = 87
		Player.Units[0] = NewUnit(char.Adventurer, team.Ally, 0)
		Player.Units[1] = NewUnit(char.Miner, team.Ally, 0)
		Player.Units[2] = NewUnit(char.Fisherman, team.Ally, 0)
		Player.Units[3] = NewUnit(char.Bowyer, team.Ally, 0)
		Player.Units[4] = NewUnit(char.Smith, team.Ally, 0)
		Player.Units[5] = NewUnit(char.Cook, team.Ally, 0)
		Player.Units[6] = NewUnit(char.Kid, team.Ally, 0)

		for i := range 1 {
			var pickup = NewPickup(0, pickup.Crystal, 0)
			pickup.Mask, pickup.SlotUI = geometry.Area{}, i
			SceneHUD.Pickups = append(SceneHUD.Pickups, pickup)
		}
	}

	if keyboard.IsKeyJustPressed(key.RightArrow) && CurrentZone.Kind < zone.Hell {
		CurrentZone = Zones[CurrentZone.Kind+1]
		PlayAmbience(CurrentZone.Kind)
	}
	if keyboard.IsKeyJustPressed(key.LeftArrow) && CurrentZone.Kind > zone.Field {
		CurrentZone = Zones[CurrentZone.Kind-1]
		PlayAmbience(CurrentZone.Kind)
	}

	for i := range 10 {
		if keyboard.IsKeyJustPressed(key.Number0 + key.Enum(i)) {
			if keyboard.IsKeyPressed(key.Dot) {
				TimeScale = float32(i) / 10
			} else {
				TimeScale = float32(i)
			}
		}
	}

	switch DebugMode {
	case DebugOff:
		if Settings.ShowFPS {
			View.DrawDebugInfo(false)
		}
	case DebugGame:
		View.DrawGrid(1, TileSize, TileSize, color.RGBA(0, 0, 0, 100))
		View.DrawGrid(1, TileSize*100, TileSize*100, palette.Black)
		View.DrawDebugInfo(false)
		for _, u := range Units {
			View.DrawShape(u.X, u.Y, u.Width, u.Height, 0, 0, DebugUnitColor, geometry.Area{})
		}
		for _, u := range Units {
			var hb = u.Hitbox()
			View.DrawShape(hb.X, hb.Y, hb.Width, hb.Height, 0, hb.Roundness, DebugHitboxColor, geometry.Area{})
			if u.ContainsPoint(View.MousePosition()) {
				DebugHoveredUnit = u
			}
		}
		// for _, cols := range Collisions {
		// 	for _, s := range cols {
		// 		View.DrawShape(s.X, s.Y, s.Width, s.Height, s.Angle, 0, DebugCollisionColor, geometry.Area{})
		// 	}
		// }

		var hovered = DebugHoveredUnit
		if hovered != nil {
			if condition.TrueEvery(0.1, -111) {
				debugInfo = text.New("\nstate: ", debugStates[hovered.State], "\n",
					"act timer: ", number.Round(hovered.ActTimer, 1), "\n",
					"hurt timer: ", number.Round(hovered.HurtTimer, 1), "\n",
					"velocity: ", number.Round(hovered.VelocityX, 1), " | ", number.Round(hovered.VelocityY, 1), "\n",
					"move speed: ", number.Round(hovered.MoveSpeedX, 1), "\n",
					"returning: ", hovered.IsReturning, "\n",
					"sleep timer: ", number.Round(hovered.Values.DisablesTimer, 1), "\n",
				)
			}

			var topX, topY = View.PointFromEdge(0, 0)
			View.DrawText(debugInfo, topX, topY, 50, 0, palette.White, geometry.Area{})
		}
	case DebugProfile:
		var x, y = View.PointFromEdge(0.5, 0)
		var mx, my = View.MousePosition()
		var cx, cy = CellAtPoint(mx, my)
		debugCoords.Set("Mouse[", int(mx), ", ", int(my), "] Cell[", int(cx), ", ", int(cy), "]")
		View.DrawText(debugCoords.Get(), x, y, 50, 0, palette.White, geometry.Area{})
		View.DrawDebugInfo(true)
	}
}

// private ========================================================

var debugStates = []string{
	state.Idling: "idle", state.Moving: "walk",
	state.HurtStart: "hurt", state.Hurting: "hurt",
	state.DyingStart: "dying", state.Dying: "dying", state.DyingEnd: "dying", state.Decaying: "dead",
	state.WaitingToBeSummoned: "waiting to be summoned",
	state.ActStart:            "act prepare", state.ActPreparing: "act prepare", state.ActTrigger: "act prepare",
	state.ActRecovering: "act recover", state.ActEnd: "act recover"}
var debugInfo = ""
var debugCoords text.Dynamic
