package game

import (
	"fmt"
	"game/code/constants/state"
	"game/code/constants/team"
)

func UpdateBots() {
	var summon = EvaluateBotSummon()
	fmt.Printf("summon: %v\n", summon)
}

// private ========================================================

func EvaluateBotSummon() float32 { // whether a new summon is needed (vulnerable ally/enemy lane)
	var w, _ = View.Size()

	var totalX, totalAllies float32 = 0, 0
	for _, u := range Units {
		if u.Team == team.Ally && u.IsAlive() && u.IsLaner() && u.State != state.Decaying {
			totalX += u.X + w/2
			totalAllies++
		}
	}
	return max(totalX, 0) / w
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
