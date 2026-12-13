package game

import (
	"fmt"
	"game/code/constants/state"
	"game/code/constants/team"
)

func UpdateBots() {
	var lanesEval = EvaluateBotSummon()
	fmt.Printf("lanesEval: %v\n", lanesEval)
}

// private ========================================================

func EvaluateBotSummon() [3]float32 { // whether a new summon is needed per lane (vulnerable ally/enemy lane)
	var w, _ = View.Size()
	var eval = [3]float32{}

	for _, u := range Units {
		if u.Team == team.Ally && u.IsAlive() && u.IsLaner() && u.State != state.Decaying {
			eval[u.Lane/2] += max(u.X+w/2, 0) / w
		}
	}
	return eval
}
func EvaluateBotDefender() float32 {
	return 0
}
func EvaluateBotFighter() float32 {
	return 0
}
func EvaluateBotBackliner() float32 {
	return 0
}
func EvaluateBotSupplier() float32 {
	return 0
}
func EvaluateBotGriefer() float32 {
	return 0
}
