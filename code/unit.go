package game

import (
	"game/code/constants/base"
	char "game/code/constants/character"
	e "game/code/constants/effect"
	"game/code/constants/entrance"
	"game/code/constants/icon"
	"game/code/constants/lane"
	"game/code/constants/pickup"
	"game/code/constants/role"
	"game/code/constants/sound"
	"game/code/constants/splash"
	"game/code/constants/state"
	"game/code/constants/team"
	"pure-game-kit/packages/assets"
	"pure-game-kit/packages/geometry"
	"pure-game-kit/packages/graphics"
	"pure-game-kit/packages/motion"
	"pure-game-kit/packages/motion/particles"
	"pure-game-kit/packages/utility/collection"
	"pure-game-kit/packages/utility/color"
	"pure-game-kit/packages/utility/color/palette"
	"pure-game-kit/packages/utility/number"
	"pure-game-kit/packages/utility/point"
	"pure-game-kit/packages/utility/random"
	"pure-game-kit/packages/utility/text"
)

type Unit struct {
	graphics.Object
	Health    int
	Values    Values
	Character char.Enum
	Lane      lane.Enum
	Team      team.Enum
	Anim      *motion.Animation[assets.ImageId]
	HealthBar *HealthBar
	Particles *particles.System
	State     state.Enum

	Effects           map[e.Enum]Values
	EffectsKeysSorted []uint8
	EffectsLabel      *graphics.Object
	EffectsDynamic    text.Dynamic

	VelocityX, VelocityY, Z float32

	IsGrounded, IsAtWall bool
	IsReturning          bool // for OffLaners only

	IsGoingThroughUnits bool // used only by Adventurer character (but may be useful for other stuff too perhaps)

	UnitFront, UnitBehind, ClosestEnemyInRange, LastHurtBy *Unit

	Following *Unit // used only by the Wolf character

	Carrying []*Pickup

	LastX, LastY, MoveSpeedX float32
	ActTimer, HurtTimer      float32 // negative values can be used for "time since last"
	LastState                state.Enum

	TutorialForbidSummon bool
}

var Units []*Unit = make([]*Unit, 0, 16)
var Collisions = [lane.COUNT][]geometry.Shape{}
var PinnedUnit *Unit

func NewUnit(character char.Enum, fromTeam team.Enum, lane lane.Enum) *Unit {
	var char = Characters[character]
	var anim = motion.NewAnimation(0, false, char.Animations.Idle...)
	var disablesLabel = graphics.NewTextbox(0, 0, 64, 12, 0)
	var unit = Unit{Object: graphics.NewSprite(-2000, -2000, 1, 0), Character: character, Team: fromTeam, Lane: lane,
		Anim: &anim, ActTimer: number.NaN(), HurtTimer: number.NaN(), LastState: state.WaitingToBeSummoned,
		Effects: make(map[e.Enum]Values, 8), Particles: particles.NewSystem(),
		EffectsLabel: &disablesLabel,
	}

	unit.EffectsLabel.Details.FillColor, unit.EffectsLabel.Details.TextLineHeight = 0, 8
	unit.EffectsLabel.Details.TextAlignX, unit.EffectsLabel.Details.TextAlignY = 0.5, 0.5
	unit.EffectsLabel.Details.TextShadowColor, unit.EffectsLabel.Details.TextShadowWeight = 0, 0
	unit.EffectsLabel.Details.OutlineSize, unit.EffectsLabel.Details.OutlineColor = 0.4, palette.Black

	if len(anim.Frames) == 0 {
		anim.Frames = char.Animations.Move
	}

	if fromTeam == team.Ally {
		unit.State = state.WaitingToBeSummoned
	}

	unit.draw() // update frame size
	unit.PrepareSpawn()
	return &unit
}

//=================================================================

func (u *Unit) Hitbox(additionalWidth ...float32) geometry.Shape {
	var char = Characters[u.Character]
	var hitbox = char.Hitbox
	if u.IsFacingLeft() {
		hitbox.X *= -1
	}
	hitbox.X, hitbox.Y = u.X+hitbox.X, u.Y+hitbox.Y
	if len(additionalWidth) == 1 {
		hitbox.Width += additionalWidth[0]
	}
	return hitbox
}
func (u *Unit) MyEntrance() (entrance *Entrance) {
	return Bases[u.Team].Entrances[u.Lane/2]
}
func (u *Unit) EnemyEntrance() (canBeActedUpon bool, entrance *Entrance) {
	var e *Entrance
	if u.IsLaner() || u.IsOffLaner() {
		e = Bases[1-u.Team].Entrances[u.Lane/2]
		var actRange = float32(u.Values.ActRange) * TileSize
		var melee = u.Values.ActRange <= 1 && number.IsWithin(u.X, e.Tiles[0].X, TileSize/2)
		var ranged = u.Values.ActRange > 1 && number.Absolute(u.X-e.Tiles[0].X) < actRange
		canBeActedUpon = !e.IsOpen() && e.Health > 0 && (melee || ranged)
	}
	return canBeActedUpon, e
}
func (u *Unit) IsLaner() bool {
	return u.Lane == lane.Lower || u.Lane == lane.Middle || u.Lane == lane.Upper
}
func (u *Unit) IsOffLaner() bool {
	return u.Values.Role == role.Collector || u.Values.Role == role.Griefer || u.Values.Role == role.Supplier
}
func (u *Unit) IsGarrisoner() bool {
	return u.Lane >= lane.Garrison1
}
func (u *Unit) IsSummoned() bool {
	return u != nil && u.State != state.WaitingToBeSummoned && u.State != state.Revived
}
func (u *Unit) IsOutsideOwnBase() bool {
	if u.IsGarrisoner() {
		return false
	}
	var myEntrance = Bases[u.Team].Entrances[u.Lane/2]
	if u.Team == team.Ally && u.X > myEntrance.Tiles[0].X {
		return true
	} else if u.Team == team.Enemy && u.X < myEntrance.Tiles[0].X {
		return true
	}
	return false
}
func (u *Unit) IsInsideEnemyBase(offset float32) bool {
	var _, entrance = u.EnemyEntrance()
	if entrance != nil && u.Team == team.Enemy && u.X < entrance.Tiles[0].X-offset {
		return true
	} else if entrance != nil && u.Team == team.Ally && u.X > entrance.Tiles[0].X+offset {
		return true
	}
	return false
}
func (u *Unit) IsOnScreen() bool {
	var bounds = View.Bounds()
	bounds.Width -= u.Width / 2
	bounds.Height -= u.Height / 2
	return bounds.ContainsPoint(u.X, u.Y)
}
func (u *Unit) IsAlive() bool {
	return u.Values.MaxHealth == 0 || u.Health > 0
}
func (u *Unit) IsFacingLeft() bool {
	return (u.Team == team.Enemy && !u.IsReturning) || (u.Team == team.Ally && u.IsReturning)
}
func (u *Unit) IsUnitInRange(unit *Unit) bool {
	return number.IsWithin(unit.X, u.X, float32(u.Values.ActRange)*TileSize)
}
func (u *Unit) IsAbleToAct() bool {
	return (number.IsNaN(u.ActTimer) || u.ActTimer < 0) && u.Values.DisablesTimer == 0
}

func (u *Unit) PrepareSpawn() {
	u.ActTimer, u.HurtTimer = number.NaN(), number.NaN()
	u.Details.Tint = palette.White
	u.Values = Characters[u.Character].Values
	u.IsReturning, u.Health = false, u.Values.MaxHealth
	u.VelocityX, u.VelocityY = 0, 0
	u.EffectsKeysSorted = collection.Clear(u.EffectsKeysSorted)
	u.Values.DisablesTimer = 0
	clear(u.Effects)

	if u.IsGarrisoner() {
		u.ApplyEffect(e.MoreRangeOnGarrison)
	}

	var col = Collisions[u.Lane]
	var hb = u.Hitbox()
	var laneY = col[0].Y - col[0].Height/2 - hb.Height/2 - 8
	switch u.Lane {
	case lane.Lower, lane.LowerOff:
		u.X, u.Y = TileSize*9.8, laneY
	case lane.Middle, lane.MiddleOff:
		u.X, u.Y = TileSize*8.8, laneY
	case lane.Upper, lane.UpperOff:
		u.X, u.Y = TileSize*7.8, laneY
	case lane.Garrison1, lane.Garrison2, lane.Garrison3:
		u.X, u.Y = CurrentZone.Ground.Width/2+u.Width/2, laneY-24
	case lane.GarrisonPlus1, lane.GarrisonPlus2, lane.GarrisonPlus3:
		u.X, u.Y = PointAtCell(18.5, 3)
	}
	if u.IsOffLaner() {
		u.Y += TileSize / 2
	}

	if u.Team == team.Ally {
		if Bases[u.Team].Kind < base.Barrack {
			u.X = CurrentZone.Ground.Width/2 + u.Width/2
		}
		u.X = -u.X - hb.Width/2
	} else if Bases[u.Team].Kind < base.Barrack {
		u.X = CurrentZone.Ground.Width/2 + hb.Width/2
	}

	u.HealthBar = NewHealthBar(hb.Width-1, u.Team, u.IsOffLaner())
}
func (u *Unit) Update() {
	if u == nil {
		return
	}

	u.ActTimer -= DeltaTimeScaled()
	u.HurtTimer -= DeltaTimeScaled()
	u.Values.DisablesTimer = max(u.Values.DisablesTimer-DeltaTimeScaled(), 0)

	if !u.IsSummoned() && (number.IsNaN(u.HurtTimer) || u.HurtTimer < -u.Values.ReviveTimer) {
		u.State = state.WaitingToBeSummoned
		return
	}

	u.Anim.TimeScale = TimeScale
	u.Z = laneZs[u.Lane]

	u.Mask = laneMasks[u.Lane] // applied every frame to account for any changes in lane
	if (u.X < 0 && Bases[team.Ally].Kind < base.Barrack) || (u.X > 0 && Bases[team.Enemy].Kind < base.Barrack) {
		u.Mask = geometry.Area{}
	}

	var behavior = Behaviors[u.Character]
	if TimeScale > 0 {
		u.updateEffects()
		u.applyState()
		if behavior != nil && u.State != state.Decaying {
			behavior(u)
		}
		u.actUponState()
		u.applyPhysics()
		u.applyCollisions()
	} else if TimeScale == 0 && u.Character == char.Fisherman && behavior != nil && u.State != state.Decaying {
		behavior(u) // edge case - render fisherman cord and hook during pause
	}
	u.draw()
	for i, p := range u.Carrying {
		p.Update()
		var hb = u.Hitbox()
		var offsetX = hb.Width/2 + TileSize/3
		if u.IsFacingLeft() {
			offsetX *= -1
		}

		p.Mask = u.Mask
		p.X, p.Y = point.MoveToPointSmooth(p.X, p.Y, hb.X+offsetX, hb.Y-float32(i)*TileSize/2, 25*DeltaTimeScaled())
	}

	if TimeScale > 0 {
		u.Particles.Update()

		var speedX = number.Absolute(u.X-u.LastX) / DeltaTimeScaled() // smooth out for FPS dips
		u.MoveSpeedX = u.MoveSpeedX + (speedX-u.MoveSpeedX)*0.15      // 0.15 = how fast it catches up
		if number.IsNaN(u.MoveSpeedX) || u.MoveSpeedX < 0.01 {
			u.MoveSpeedX = 0
		}
		u.LastX, u.LastY = u.X, u.Y
	}
	u.LastState = u.State
}

func (u *Unit) ProjectHealth(value int) (remainingHealth int) {
	if !u.IsAlive() || u.State == state.Decaying {
		return u.Health
	}
	if u.Values.Role <= role.Defender && value > 0 {
		return min(u.Health+value, u.Values.MaxHealth)
	}
	if u.Values.Role >= role.Defender && value < 0 {
		value = min(value+u.Values.ActPoints, 0)
	}
	return u.Health + value
}
func (u *Unit) AffectHealth(value int, particles bool, hurtBy *Unit) {
	if u.IsOffLaner() || (hurtBy != nil && hurtBy.Team == u.Team) {
		return
	}

	var newHealth = u.ProjectHealth(value)
	if newHealth != u.Health {
		u.Health = newHealth

		if value < 0 {
			u.LastHurtBy = hurtBy
			u.HurtTimer = 0.5

			if particles {
				u.Particles.EmitFromLine((-value)*3, u.X, u.Y-6, u.X, u.Y+6, u.particlesBlood)
			}
		} else {
			PlaySound(sound.Heal)
			if particles {
				u.Particles.EmitFromPoint(value*3, u.X, u.Y, u.particlesHeal)
			}
		}
	}
}

func (u *Unit) ApplyEffect(effect e.Enum) {
	var exceptions = effect != e.Dead && effect != e.Tutorial2
	if effect == e.NONE || (exceptions && !u.IsAlive()) || u.Character == char.Dummy {
		return
	}

	var eff, has = u.Effects[effect]
	if !has {
		u.Effects[effect] = Effects[effect]
		u.EffectsKeysSorted = append(u.EffectsKeysSorted, uint8(effect))
		collection.SortNumbers(u.EffectsKeysSorted...)
		u.TickEffect(effect)
	} else if eff.EffectTimer != number.Infinity() {
		u.RemoveEffect(effect) // this effect has a timer
		u.ApplyEffect(effect)  // refresh it
	}
}
func (u *Unit) TickEffect(effect e.Enum) {
	var _, has = u.Effects[effect]
	if !has {
		return
	}
	var values = u.Effects[effect]
	u.Values.MaxHealth += values.MaxHealth
	u.Values.ReviveTimer += values.ReviveTimer
	u.Values.MoveSpeed += values.MoveSpeed
	u.Values.ActPoints += values.ActPoints
	u.Values.ActRange += values.ActRange
	u.Values.ActTimer += values.ActTimer
	u.Values.DisablesTimer += values.DisablesTimer
}
func (u *Unit) RemoveEffect(effect e.Enum) {
	var _, has = u.Effects[effect]
	if !has {
		return
	}

	var values = u.Effects[effect]
	u.Values.MaxHealth -= values.MaxHealth
	u.Values.ReviveTimer -= values.ReviveTimer
	u.Values.MoveSpeed -= values.MoveSpeed
	u.Values.ActPoints -= values.ActPoints
	u.Values.ActRange -= values.ActRange
	u.Values.ActTimer -= values.ActTimer
	u.Values.DisablesTimer = max(u.Values.DisablesTimer-values.DisablesTimer, 0)

	delete(u.Effects, effect)
	u.EffectsKeysSorted = collection.Remove(u.EffectsKeysSorted, uint8(effect))
}

func (u *Unit) TimerIconEffect(effect e.Enum) string {
	var eff = u.Effects[e.Enum(effect)]
	if eff.EffectTimer == number.Infinity() || eff.EffectTimer == 0 || Effects[effect].EffectTimer < 0.15 {
		return "" // no timers when infinite, 0 or too short (see Bear for too short one)
	}

	var max = Effects[effect].EffectTimer
	if effect == e.Dead {
		max = u.Values.ReviveTimer
	}

	var progress = number.Round(number.Map(eff.EffectTimer, 0, max, float32(icon.Time0), float32(icon.Time16)))
	return Tags[uint8(progress)]
}

// private ========================================================

const gravity, ground_friction = 256.0, 400.0

var laneZs = [lane.COUNT]float32{
	lane.Lower: 0, lane.LowerOff: 0.5, lane.Middle: 1, lane.MiddleOff: 1.5, lane.Upper: 2, lane.UpperOff: 2.5,
	lane.Garrison1: 0, lane.Garrison2: 1, lane.Garrison3: 2,
	lane.GarrisonPlus1: 2.5, lane.GarrisonPlus2: 2.5, lane.GarrisonPlus3: 2.5,
}
var laneMasks = map[lane.Enum]geometry.Area{
	lane.Lower:     geometry.NewArea(0, 0, 556, 1000),
	lane.LowerOff:  geometry.NewArea(0, 0, 556, 1000),
	lane.Middle:    geometry.NewArea(0, 0, 492, 1000),
	lane.MiddleOff: geometry.NewArea(0, 0, 492, 1000),
	lane.Upper:     geometry.NewArea(0, 0, 428, 1000),
	lane.UpperOff:  geometry.NewArea(0, 0, 428, 1000),
}
var teamColors = [team.COUNT]uint{team.Ally: palette.Green, team.Enemy: palette.Red}
var effectsToRemove []e.Enum

func (u *Unit) particlesBlood(p *particles.Particle) (alive bool) {
	if p.Age == 0 {
		p.CustomData["y"] = random.Range(p.Y+u.Height/2-4, p.Y+u.Height/2+4)
		p.Scale = random.Range[float32](0.2, 3)
		p.VelocityX = random.Range[float32](30, 50)
		p.VelocityY = random.Range[float32](-20, 20)
		p.Color = random.Range[uint](128, 255) // only red

		if u.Team == team.Ally {
			p.VelocityX *= -1
		}
	}

	var dt = DeltaTimeScaled()
	p.Age += dt
	p.VelocityY += gravity / 2 * dt

	p.X += p.VelocityX * dt
	p.Y += p.VelocityY * dt

	if p.Y > p.CustomData["y"].(float32) {
		p.Y = p.CustomData["y"].(float32)
		p.VelocityX, p.VelocityY = 0, 0
	}

	var alpha = number.Map(p.Age, 1.0, 1.5, 255, 0)
	var col = color.RGBA(byte(p.Color), 0, 0, byte(number.Limit(alpha, 0, 255)))
	View.DrawShape(p.X, p.Y, p.Scale, p.Scale, 0, 1, col, u.Mask)
	return p.Age < 1.5
}
func (u *Unit) particlesGround(p *particles.Particle) (alive bool) {
	if p.Age == 0 {
		p.CustomData["y"] = random.Range(p.Y-4, p.Y+4)
		p.Scale = random.Range[float32](0.2, 3)
		p.VelocityX = random.Range[float32](-40, 40)
		p.VelocityY = random.Range[float32](-50, -30)
		p.Color = color.Darken(palette.Brown, random.Range[float32](-0.5, 0.5))
	}

	var dt = DeltaTimeScaled()
	p.Age += dt
	p.VelocityY += gravity / 2 * dt

	p.X += p.VelocityX * dt
	p.Y += p.VelocityY * dt

	if p.Y > p.CustomData["y"].(float32) {
		p.Y = p.CustomData["y"].(float32)
		p.VelocityX, p.VelocityY = 0, 0
	}

	var alpha = number.Map(p.Age, 1.0, 1.5, 255, 0)
	var r, g, b, _ = color.Channels(p.Color)
	var col = color.RGBA(r, g, b, byte(number.Limit(alpha, 0, 255)))
	View.DrawShape(p.X, p.Y, p.Scale, p.Scale, 0, 1, col, u.Mask)
	return p.Age < 1.5
}
func (u *Unit) particlesHeal(p *particles.Particle) (alive bool) {
	if p.Age == 0 {
		p.CustomData["offset"] = random.Range[float32](0, 1)
		p.Scale = random.Range[float32](0.2, 3)
		p.X, p.Y = random.Range(p.X-16, p.X+16), random.Range(p.Y-16, p.Y+16)
		p.VelocityY = random.Range[float32](-30, -10)
		p.Color = color.Brighten(palette.Green, random.Range[float32](-0.2, 0.2))
	}

	var dt = DeltaTimeScaled()
	p.Age += dt
	p.VelocityX = (number.Sine(p.Age*10) * p.CustomData["offset"].(float32)) * 10
	p.VelocityY -= gravity / 20 * dt

	p.X += p.VelocityX * dt
	p.Y += p.VelocityY * dt

	var alpha = number.Map(p.Age, 1.0, 1.5, 255, 0)
	var r, g, b, _ = color.Channels(p.Color)
	var col = color.RGBA(r, g, b, byte(number.Limit(alpha, 0, 255)))
	View.DrawShape(p.X, p.Y, p.Scale, p.Scale, 0, 1, col, u.Mask)
	return p.Age < 1.5
}

func (u *Unit) applyState() {
	var canBeActedUpon, entrance = u.EnemyEntrance()
	var canAct = u.IsAbleToAct()
	var enemyEntranceInRange = canBeActedUpon && entrance != nil && !u.Values.CannotActVsEntrances
	var hasMeleeTarget = u.UnitFront != nil && u.Team != u.UnitFront.Team
	var melee = canAct && (hasMeleeTarget || enemyEntranceInRange) && u.Values.ActRange == 1 && u.Values.Role != role.Defender
	var canMove = !u.IsAtWall && u.IsGrounded // Defenders act only against units (unless specified by behavior) ^ ^ ^ ^ ^ ^ ^

	var closestDistX = number.ValueBiggest[float32]()
	var actRange = float32(u.Values.ActRange) * TileSize
	u.ClosestEnemyInRange = nil
	for _, t := range Units {
		if u == t || !t.IsAlive() || t.IsOffLaner() {
			continue
		}

		var distX = number.Absolute(t.X - u.X)
		var allyEnemy, enemyAlly = u.Team == team.Ally && t.Team == team.Enemy, u.Team == team.Enemy && t.Team == team.Ally
		var isEnemy = allyEnemy || enemyAlly
		var isInFront = (allyEnemy && u.X < t.X) || (enemyAlly && u.X > t.X)
		var closeEnough = distX < actRange
		if isInFront && isEnemy && distX < closestDistX && closeEnough && !t.IsInsideEnemyBase(TileSize) {
			closestDistX = distX
			u.ClosestEnemyInRange = t
		}
	}
	var ranged = u.Values.ActRange > 1 && u.Values.Role == role.Backliner && (u.ClosestEnemyInRange != nil || enemyEntranceInRange)
	var garrisonOrNot = !u.IsGarrisoner() || (u.IsGarrisoner() && u.IsOnScreen())
	var myEntrance *Entrance
	if u.IsLaner() {
		myEntrance = Bases[u.Team].Entrances[u.Lane/2]
	}
	var sameLaneWithTarget = u.ClosestEnemyInRange != nil && u.Lane == u.ClosestEnemyInRange.Lane
	var openDoorShoot = u.IsLaner() && !u.IsOutsideOwnBase() && myEntrance.IsOpen() && sameLaneWithTarget
	var canShoot = u.IsOutsideOwnBase() || openDoorShoot
	canBeActedUpon = canBeActedUpon && u.Values.Role == role.Backliner
	if u.IsGarrisoner() {
		canShoot = true
	}

	if u.State == state.Moving && u.IsAlive() && (!u.IsGrounded || u.MoveSpeedX < 0.01) {
		u.State = state.Idling
	} else if u.State == state.Idling && u.UnitFront == nil && canMove && u.IsAlive() && !canBeActedUpon {
		u.State = state.Moving
	}

	if u.State == state.Summoned && u.LastState == state.Summoned {
		u.State = state.Moving // first frame is event, second frame (now) starts walking
	}

	if u.State == state.ActEnd && u.IsAlive() {
		u.State = state.Idling
	} else if u.State == state.ActRecovering && u.Anim.IsJustFinished() {
		u.State = state.ActEnd
	} else if u.State == state.ActTrigger {
		u.State = state.ActRecovering
	} else if u.State == state.ActPreparing && u.Anim.IsJustFinished() {
		u.State = state.ActTrigger
	} else if u.State == state.ActStart {
		u.State = state.ActPreparing
	} else if (u.State == state.Idling || u.State == state.Moving) && melee && !u.IsOffLaner() {
		u.State = state.ActStart
	} else if (u.State == state.Idling || u.State == state.Moving) && ranged && garrisonOrNot && canShoot && !u.IsOffLaner() {
		if canAct {
			u.State = state.ActStart
		} else if u.IsAlive() && u.IsLaner() { // no shoot-move-shoot-move for laners - but garrisoners should
			u.State = state.Idling // enemy in range but waiting for act timer (stay in one place, don't keep walking)
		}
	}

	if u.Values.DisablesTimer > 0 && (u.State == state.Moving || u.State == state.ActStart) {
		u.State = state.Idling
	}

	if u.State == state.Hurting && u.HurtTimer < 0 && u.IsAlive() {
		u.State = state.Idling
	} else if u.State == state.HurtStart {
		u.State = state.Hurting
	}
	if u.State != state.DyingStart && u.State != state.Dying && u.State != state.DyingEnd &&
		u.State != state.Decaying && u.State != state.Hurting && u.HurtTimer > 0 {
		u.State = state.HurtStart // can interupt other states
	}

	if u.State == state.DyingEnd {
		u.State = state.Decaying
	}
	if u.State == state.Dying && u.Anim.IsJustFinished() {
		u.State = state.DyingEnd
	} else if u.State == state.DyingStart {
		u.State = state.Dying
	} else if (u.State == state.HurtStart && u.Health <= 0) || (u.State == state.Hurting && !u.IsAlive()) {
		u.State = state.DyingStart
	}

	if u.State == state.Revived {
		u.State = state.WaitingToBeSummoned
	}
	if u.State == state.Decaying && u.HurtTimer < -u.Values.ReviveTimer || u.IsGarrisoner() {
		u.State = state.Revived
	}
}
func (u *Unit) actUponState() {
	switch u.State {
	case state.WaitingToBeSummoned, state.Summoned: // empty
	case state.Idling:
		u.Anim.Frames = Characters[u.Character].Animations.Idle
		u.Anim.IsLooping, u.Anim.FPS = true, 3

		if number.IsNaN(u.Values.DisablesTimer) || u.Values.DisablesTimer <= 0 {
			u.VelocityX = 0
		}
	case state.Moving:
		if u.MoveSpeedX > 0.1 {
			u.Anim.Frames = Characters[u.Character].Animations.Move
			u.Anim.IsLooping, u.Anim.FPS = true, u.MoveSpeedX*0.25
		}

		if u.IsLaner() && u.IsInsideEnemyBase(TileSize/1.5) {
			u.HealthBar.MoveToGlory(2.5)
		} else if u.IsOffLaner() && u.IsInsideEnemyBase(-TileSize) {
			u.IsReturning = true
		}
		if u == PinnedUnit && !View.IsAreaVisible(u.Bounds()) {
			PinnedUnit = nil
		}

		u.VelocityX = float32([team.COUNT]int{u.Values.MoveSpeed, -u.Values.MoveSpeed}[u.Team])
		if u.IsAtWall { // chill out when next to a wall
			u.VelocityX = 0
		}
		if u.IsReturning {
			u.VelocityX = -u.VelocityX
		}

		if u.X < -CurrentZone.Ground.Width/2-u.Width*2 || u.X > CurrentZone.Ground.Width/2+u.Width*2 {
			u.HurtTimer = 0 // no instant delete - to have time to play glory text animation etc
			u.State = state.Decaying
		}
		if u.IsOffLaner() && u.IsReturning && !u.IsOutsideOwnBase() {
			for _, c := range u.Carrying {
				c.Mask = geometry.Area{}
				c.SlotUI = SceneHUD.FreePickupSlot()
				if c.Kind == pickup.Coin {
					c.SlotUI = len(SceneHUD.Pickups)
				} else {
					SceneHUD.PickupsCarrying--
				}
				SceneHUD.Pickups = collection.Add(SceneHUD.Pickups, c)
				Pickups = collection.Remove(Pickups, c)
			}
			u.Carrying = collection.Clear(u.Carrying)
		}
	case state.ActStart: // random delay to balance same sided units melee VVVVVVV
		u.ActTimer = u.Values.ActTimer + random.Range[float32](0, 0.1)
		u.Anim.Frames = Characters[u.Character].Animations.Prepare
		u.Anim.IsLooping, u.Anim.FPS, u.Anim.Time = false, 8, 0
		u.VelocityX = 0
		var sound = Characters[u.Character].Sounds.ActStart
		if sound != 0 {
			PlaySound(sound)
		}
	case state.ActTrigger:
		var shot = Characters[u.Character].ShotInfo
		var splashInstead = shot.CastCustomSplashInstead

		u.Anim.Frames = Characters[u.Character].Animations.Recover
		u.Anim.IsLooping, u.Anim.FPS, u.Anim.Time = false, 8, 0

		if u.Values.Role == role.Defender {
			if splashInstead != splash.NONE {
				var hb = u.Hitbox()
				Splashes = append(Splashes, NewSplash(splashInstead, u.Team, hb.X, hb.Y, u))
			}
			return // defenders cannot deal damage
		}

		var dmg = max(u.Values.ActPoints, 0)
		var canBeActedUpon, e = u.EnemyEntrance()
		if u.Values.ActRange == 1 {
			if u.UnitFront != nil {
				u.UnitFront.AffectHealth(-dmg, true, u)
				PlaySound(Characters[u.Character].Sounds.HitFlesh)
			} else if canBeActedUpon && e != nil {
				e.TakeDamage(dmg)
				if e.Health > 0 && e.Kind == entrance.Door {
					PlaySound(Characters[u.Character].Sounds.HitWood)
				} else if e.Health > 0 && (e.Kind == entrance.ShortGate || e.Kind == entrance.TallGate) {
					PlaySound(Characters[u.Character].Sounds.HitMetal)
				}
			}
			break
		}

		if u.Values.Role != role.Backliner { // non-rangers cannot shoot shots in the default way
			return // if required (like a supplier throwing a heal potion), it should happen through behaviors manually
		}

		var t = u.ClosestEnemyInRange
		if t != nil {
			if splashInstead != splash.NONE {
				var hb = u.Hitbox()
				Splashes = append(Splashes, NewSplash(splashInstead, u.Team, hb.X, hb.Y, u))
			} else {
				u.shootAt(t)
			}
		} else if canBeActedUpon && e != nil {
			if splashInstead != splash.NONE {
				var hb = u.Hitbox()
				Splashes = append(Splashes, NewSplash(splashInstead, u.Team, hb.X, hb.Y, u))
			} else {
				var x, y = e.Tiles[0].X, e.Tiles[0].Y
				if e.Kind == entrance.TallGate {
					y += TileSize
				}
				Shots = append(Shots, u.NewShot(u.X, u.Y, u.Z, x, y, laneZs[e.Lane], dmg, shot.Kind, e))
			}
			PlaySound(Characters[u.Character].Sounds.ActTrigger)
		}
	case state.ActPreparing, state.ActRecovering, state.ActEnd: // empty
	case state.HurtStart:
		u.Anim.Frames = Characters[u.Character].Animations.Hurt
		u.Anim.IsLooping, u.Anim.FPS, u.Anim.Time = false, 5, 0
		u.VelocityX = 0
	case state.Hurting: // empty
	case state.DyingStart:
		u.Anim.Frames = Characters[u.Character].Animations.Die
		u.Anim.IsLooping, u.Anim.FPS, u.Anim.Time = false, 8, 0
		u.HealthBar.FadeOut(1.5)
		u.VelocityX = 0

		for i := range u.Effects {
			u.RemoveEffect(i)
		}
		u.ApplyEffect(e.Dead)
		var eff = u.Effects[e.Dead]
		eff.EffectInfo += " (" + Characters[u.LastHurtBy.Character].Values.Name + ")"
		eff.EffectTimer = Characters[u.Character].Values.ReviveTimer
		u.Effects[e.Dead] = eff
	case state.Dying: // empty
	case state.DyingEnd:
		if u.Team == team.Ally {
			PlaySound(sound.Death)
		}
	case state.Decaying:
		if u.HurtTimer < 0 {
			u.Details.Tint = color.RGBA(255, 255, 255, byte(number.Map(u.HurtTimer, 0, -u.Values.ReviveTimer, 255, 0)))
		}
	case state.Revived:
		Units = collection.Remove(Units, u)
		if PinnedUnit == u {
			PinnedUnit = nil
		}

		if u.Team == team.Ally {
			PlaySound(sound.Revive)
			u.PrepareSpawn()
		} else {
			Units = collection.Remove(Units, u)
		}
	}
}
func (u *Unit) updateEffects() {
	if len(u.Effects) == 0 {
		return
	}

	effectsToRemove = collection.Clear(effectsToRemove)
	for k, v := range u.Effects {
		v.EffectTimer -= DeltaTimeScaled()
		if k == e.Dead {
			v.EffectTimer = Characters[u.Character].Values.ReviveTimer + u.HurtTimer
		}

		u.Effects[k] = v

		if v.EffectTimer <= 0 {
			effectsToRemove = collection.Add(effectsToRemove, k)
		}
	}
	for _, k := range effectsToRemove {
		u.RemoveEffect(k)
	}
}

func (u *Unit) applyPhysics() {
	var dt = DeltaTimeScaled()
	if u.IsGrounded {
		u.VelocityX *= 1.0 - (ground_friction/100)*dt
	}
	var canBeActedUpon, entry = u.EnemyEntrance()
	if u.IsLaner() && canBeActedUpon && entry != nil {
		u.VelocityX = 0
	}

	u.VelocityY += gravity * dt
	u.X, u.Y = u.X+u.VelocityX*dt, u.Y+u.VelocityY*dt
}
func (u *Unit) applyCollisions() {
	var hb = u.Hitbox()
	var diffX, diffY = u.X - hb.X, u.Y - hb.Y // cache hitbox and obj offset

	u.IsGrounded, u.IsAtWall = false, false
	if u.VelocityY > 0 { // collide with ground only when falling down (allows jumping up to a lane)
		for _, s := range Collisions[u.Lane] {
			if hb.Overlaps(s) {
				hb = hb.Collide(s)
				u.X, u.Y = hb.X+diffX, hb.Y+diffY

				if u.VelocityY > 30 && u.IsOutsideOwnBase() && !u.IsInsideEnemyBase(0) { // fall effects
					Splashes = append(Splashes, NewSplash(splash.Dust, 0, hb.X, hb.Y+hb.Height/2-14, u))
					PlaySound(sound.Drop)
					u.Particles.EmitFromPoint(30, hb.X, hb.Y+hb.Height/2, u.particlesGround)
				}

				if u.VelocityY > 130 {
					u.AffectHealth(int(-(u.VelocityY-130)/20), false, u) // fall damage
				}

				u.VelocityY = 0
				u.IsGrounded = true

				if s.Height > 20 { // we have a wall
					u.VelocityX = 0
					u.IsAtWall = true
				}
			}
		}
	}

	if u.IsInsideEnemyBase(TileSize / 2) {
		return
	}

	u.UnitBehind, u.UnitFront = nil, nil
	for _, other := range Units {
		var ohb = other.Hitbox()
		var anyoneDead = !u.IsAlive() || !other.IsAlive() || u.State == state.Decaying || other.State == state.Decaying
		var diffLane, isGarrison = u.Lane != other.Lane, other.IsGarrisoner() || u.IsGarrisoner()
		var intruder = !u.IsOutsideOwnBase() && other.IsInsideEnemyBase(TileSize/2)
		var _, otherFlying = CharactersFlying[other.Character]
		var _, meFlying = CharactersFlying[u.Character]
		var anyoneFlying, through = otherFlying || meFlying, u.IsGoingThroughUnits || other.IsGoingThroughUnits
		var ohbWider = other.Hitbox(2) // some small buffer to help imprecisions
		if other == u || diffLane || anyoneDead || isGarrison || !hb.Overlaps(ohbWider) || intruder || anyoneFlying || through {
			continue
		}
		var opposite = (!u.IsReturning && other.IsReturning) || (u.Team != other.Team)
		if u.IsOffLaner() && other.IsOffLaner() && opposite && u.Character != char.Wolf { // hardcode wolf, loyal boi
			u.IsReturning = true // face to face, gotta return to base
		}

		hb = hb.Collide(ohb)
		u.X, u.Y = hb.X+diffX, hb.Y+diffY
		if (!u.IsFacingLeft() && u.X < other.X) || (u.IsFacingLeft() && u.X > other.X) {
			u.UnitFront = other
		} else if (u.IsFacingLeft() && u.X < other.X) || (!u.IsFacingLeft() && u.X > other.X) {
			u.UnitBehind = other
		}
	}

	if u.Values.Role != role.Collector {
		return
	}

	var canCarry = len(u.Carrying) < u.Values.ActPoints
	var emptySlot = SceneHUD.FreePickupSlot() >= 0
	var canFitNext = len(SceneHUD.Pickups)+SceneHUD.PickupsCarrying+1 <= 4
	var allowed = emptySlot && canCarry && canFitNext
	for _, p := range Pickups {
		if p != nil && p.Lane == u.Lane && p.Overlaps(hb) && (allowed || p.Kind == pickup.Coin) {
			p.HasShadow = false
			Splashes = append(Splashes, NewSplash(splash.Pickup, 0, p.X, p.Y, u))
			u.Carrying = collection.Add(u.Carrying, p)
			Pickups = collection.Remove(Pickups, p)
			if p.Kind != pickup.Coin {
				SceneHUD.PickupsCarrying++
			}
			if len(u.Carrying) >= u.Values.ActPoints {
				u.IsReturning = true
			}
		}
	}
}
func (u *Unit) draw() {
	if len(u.Anim.Frames) == 0 {
		return
	}

	var frame = u.Anim.Frame()
	var crop = frame.CropArea()
	u.ImageId, u.Width, u.Height = frame, crop.Width, crop.Height

	if u.IsAlive() && !u.IsGarrisoner() {
		var hb = u.Hitbox()
		DrawShadow(hb.X, u.Z, hb.Width, hb.Height*0.1, 0, u.Mask)
	}

	if u.IsFacingLeft() {
		u.Width = -crop.Width
	}
	View.DrawObject(&u.Object)
	u.Width = crop.Width
}
func (u *Unit) drawEffects() {
	if u.HealthBar != nil {
		u.EffectsLabel.X, u.EffectsLabel.Y = u.HealthBar.Background.X, u.HealthBar.Background.Y-9
		u.EffectsLabel.Mask = u.Mask

		if !u.IsAlive() {
			u.EffectsLabel.Y = u.Hitbox().Y
		}

		u.EffectsDynamic.Set()
		for _, k := range u.EffectsKeysSorted {
			if e.Enum(k) == e.Tutorial1 || e.Enum(k) == e.Tutorial2 {
				continue // hardcode no indicator above unit for tutorial effects, only on hover
			}
			u.EffectsDynamic.Append(u.Effects[e.Enum(k)].EffectIconText)

			var eff = u.TimerIconEffect(e.Enum(k))
			if eff != "" {
				u.EffectsDynamic.Append(eff, " ")
			}
		}

		u.EffectsLabel.Text = u.EffectsDynamic.Get()
		View.DrawObject(u.EffectsLabel)
	}
}

func (u *Unit) shootAt(target *Unit) {
	var t = target
	var dmg = max(u.Values.ActPoints, 0)
	var prediction = t.VelocityX
	if number.Absolute(t.X-u.X) < TileSize*3 {
		prediction = 0 // target is too close - don't predict movement to not shoot behind self
	}
	var offsetX = u.Width / 3
	if u.Team == team.Enemy {
		offsetX = -u.Width / 3
	}
	var shotKind = Characters[u.Character].ShotInfo.Kind
	var proj = u.NewShot(u.X+offsetX, u.Y, u.Z, t.X+prediction, t.Y+t.Height/2-8, t.Z, dmg, shotKind, nil)
	Shots = append(Shots, proj)
	PlaySound(Characters[u.Character].Sounds.ActTrigger)
}
