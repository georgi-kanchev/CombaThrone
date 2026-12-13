package game

import (
	"fmt"
	char "game/code/constants/character"
	"game/code/constants/lane"
	"game/code/constants/state"
	"game/code/constants/team"
	"pure-game-kit/packages/execution/condition"
	"pure-game-kit/packages/utility/number"
	"pure-game-kit/packages/utility/random"
)

func UpdateBots() {
	var evalLanes = evaluateBotSummon()
	var bestLane = random.Range(0, 3)
	var bestLaneEval float32

	for i, e := range evalLanes {
		if number.Absolute(e) > bestLaneEval {
			bestLaneEval = number.Absolute(e)
			bestLane = i
		}
	}

	if condition.TrueEvery(20.0, 0xb07) {
		Units = append(Units, NewUnit(char.Troll, team.Enemy, lane.Enum(bestLane*2)))
	}
	fmt.Printf("evalLanes: %v\n", evalLanes)
	fmt.Printf("bestLane: %v\n", bestLane)
}

// private ========================================================

func evaluateBotSummon() [3]float32 { // whether a new summon is needed per lane (vulnerable ally/enemy lane)
	var eval = [3]float32{}
	const amount = 1.0 / 8 // amount of possible characters per team

	for _, u := range Units {
		if u.Team == team.Ally && u.IsAlive() && u.IsLaner() && u.State != state.Decaying {
			eval[u.Lane/2] -= amount
			if u.X > 0 {
				eval[u.Lane/2] -= amount
			}
		}
		if u.Team == team.Enemy && u.IsAlive() && u.IsLaner() && u.State != state.Decaying {
			eval[u.Lane/2] += amount
			if u.X < 0 {
				eval[u.Lane/2] += amount
			}
		}
	}
	return eval
}
func evaluateBotDefender() float32 {
	return 0
}
func evaluateBotFighter() float32 {
	return 0
}
func evaluateBotBackliner() float32 {
	return 0
}
func evaluateBotSupplier() float32 {
	return 0
}
func evaluateBotGriefer() float32 {
	return 0
}
