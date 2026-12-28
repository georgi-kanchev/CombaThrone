package game

import (
	char "game/code/constants/character"
	"game/code/constants/lane"
	"game/code/constants/role"
	"game/code/constants/state"
	"game/code/constants/team"
	"pure-game-kit/packages/utility/number"
	"pure-game-kit/packages/utility/random"
)

func UpdateBots() {
	// var evalLanes = evaluateBotSummon()
	var bestLane = random.Range(0, 3)
	// var bestLaneEval float32

	// for i, e := range evalLanes {
	// 	if number.Absolute(e) > bestLaneEval {
	// 		bestLaneEval = number.Absolute(e)
	// 		bestLane = i
	// 	}
	// }

	if number.IsInfinity(botSummonTimer) && len(Units) > 0 { // first summon of the player, acts as init or start of battle
		botSummonTimer = 5 // so force bot summon
		botCharsPool = CurrentZone.CharsInBattle
	}

	botSummonTimer -= DeltaTimeScaled()

	if botSummonTimer < 0 {
		botSummonTimer = 20
		Units = append(Units, NewUnit(char.Troll, team.Enemy, lane.Enum(bestLane*2)))
	}
}

// private ========================================================

var botSummonTimer = number.Infinity()
var botCharsPool [6]char.Enum

// func evaluateBotSummon() [3]float32 { // whether a new summon is needed per lane (vulnerable ally/enemy lane)
// 	var eval = [3]float32{}
// 	const amount = 1.0 / 8 // amount of possible characters per team

//		for _, u := range Units {
//			if u.Team == team.Ally && u.IsAlive() && u.IsLaner() && u.State != state.Decaying {
//				eval[u.Lane/2] -= amount
//				if u.X > 0 {
//					eval[u.Lane/2] -= amount
//				}
//			}
//			if u.Team == team.Enemy && u.IsAlive() && u.IsLaner() && u.State != state.Decaying {
//				eval[u.Lane/2] += amount
//				if u.X < 0 {
//					eval[u.Lane/2] += amount
//				}
//			}
//		}
//		return eval
//	}
func evaluateBotDefender() [3]float32 {
	var index = lookForCharInBotPool(role.Defender)
	if index < 0 { // no available defender in pool
		return [3]float32{}
	}
	return evaluateBotLaneAdvantage()
}
func evaluateBotFighter() [3]float32 {
	var fig = lookForCharInBotPool(role.Fighter)
	var def = lookForCharInBotPool(role.Defender)
	var eval = [3]float32{}
	if fig < 0 { // no available fighter in pool
		return eval
	}

	if fig >= 0 && def < 0 { // no defenders in the pool, gotta defend
		return evaluateBotLaneAdvantage()
	}

	for _, u := range Units { // fighters look for empty lanes (amount of units per team)
		if !u.IsAlive() || !u.IsLaner() || u.State == state.Decaying {
			continue
		}
		if u.Team == team.Ally {
			eval[u.Lane/2] -= 1
			if u.X > 0 {
				eval[u.Lane/2] -= 1
			}
		}
		if u.Team == team.Enemy {
			eval[u.Lane/2] += 1
			if u.X < 0 {
				eval[u.Lane/2] += 1
			}
		}
	}
	return eval
}
func evaluateBotBackliner() [3]float32 {
	return [3]float32{}
}
func evaluateBotSupplier() [3]float32 {
	return [3]float32{}
}
func evaluateBotGriefer() [3]float32 {
	return [3]float32{}
}
func evaluateBotLaneAdvantage() [3]float32 {
	var eval = [3]float32{}
	for _, u := range Units {
		if !u.IsAlive() || !u.IsLaner() || u.State == state.Decaying {
			continue
		}
		if u.Team == team.Ally {
			eval[u.Lane/2] -= 1
			if u.X > 0 {
				eval[u.Lane/2] -= 1
			}
		}
		if u.Team == team.Enemy {
			eval[u.Lane/2] += 1
			if u.X < 0 {
				eval[u.Lane/2] += 1
			}
		}
	}
	return eval
}

func lookForCharInBotPool(targetRole role.Enum) (index int) {
	for i, v := range botCharsPool {
		if Characters[v].Values.Role == targetRole {
			return i
		}
	}
	return -1
}
