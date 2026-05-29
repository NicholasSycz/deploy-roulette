package factors
import (
	"fmt"
	"math/rand"
)

func ScoreChaos() (int, string) {
	score := rand.Intn(31) - 15
	reason := ""
	switch {
		case score > 0:
			reason = fmt.Sprintf("The gods smile upon you (+%d)", score)
		case score == 0:
			reason = "The dice landed on their edge."
		case score < 0:
			reason = fmt.Sprintf("You'd be better off going to bed now (-%d)", -score)
		default:
			reason = "The universe is indifferent to your fate."
	}
	return score, reason
}
