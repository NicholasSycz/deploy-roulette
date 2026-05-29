package factors

// TODO: Implement ScoreIncident(daysSinceIncident int) (int, string).
// Rules:
//   daysSinceIncident < 0  → unknown, return 0 and a neutral reason
//   0–7 days               → -40  (still bleeding)
//   8–30 days              → -10  (scar tissue forming)
//   31+ days               → +10  (living in blissful denial)
func ScoreIncident(daysSinceIncident int) (int, string) {
	switch {
	case daysSinceIncident < 0:
		return 0, "Unknown incident status. Proceed with caution."
	case daysSinceIncident <= 7:
		return -40, "Recent incident detected! The system is still bleeding."
	case daysSinceIncident <= 30:
		return -10, "Incident occurred within the last month. Scar tissue is forming."
	default:
		return 10, "No recent incidents. Living in blissful denial!"
	}
}
