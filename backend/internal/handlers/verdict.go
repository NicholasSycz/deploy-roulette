package handlers
import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/nicholassycz/deploy-roulette/internal/factors"
)

type Factor struct {
	Name   string `json:"name"`
	Score  int    `json:"score"`
	Reason string `json:"reason"`
}

type Response struct {
	Score   int      `json:"score"`
	Verdict string   `json:"verdict"`
	Reason  string   `json:"reason"`
	Factors []Factor `json:"factors"`
}


func verdictFromScore(score int) string {
	switch {
	case score >= 80:
		return "SHIP IT!"
	case score >= 50:
		return "Fuck it, ship it!"
	case score >= 20:
		return "Maybe not..."
	default:
		return "CRITICAL FAILURE - ABSOLUTELY NOT"
	}
}
  
func Verdict(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	daysStr := r.URL.Query().Get("days_since_incident")
	days, err := strconv.Atoi(daysStr)
	if err != nil {
		days = -1
	}

	incidentScore, incidentReason := factors.ScoreIncident(days)
	mercuryScore, mercuryReason := factors.ScoreMercury()
	chaosScore, chaosReason := factors.ScoreChaos()
	dayScore, dayReason := factors.ScoreDay()
	timeScore, timeReason := factors.ScoreTime()

	factorsList := []Factor{
		{Name: "Incident", Score: incidentScore, Reason: incidentReason},
		{Name: "Mercury Retrograde", Score: mercuryScore, Reason: mercuryReason},
		{Name: "Cosmic Chaos", Score: chaosScore, Reason: chaosReason},
		{Name: "Day of Week", Score: dayScore, Reason: dayReason},
		{Name: "Time of Day", Score: timeScore, Reason: timeReason},
	}

	totalScore := 50
	for _, factor := range factorsList {
		totalScore += factor.Score
	}

	resp := Response{
		Score:   totalScore,
		Verdict: verdictFromScore(totalScore),
		Reason:  "Based on the combined factors.",
		Factors: factorsList,
	}

	json.NewEncoder(w).Encode(resp)
}
