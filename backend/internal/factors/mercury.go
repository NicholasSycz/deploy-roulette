package factors

import "time"

// mercuryRetrogradePeriods lists known retrograde windows through 2027.
// Each entry is a [start, end] pair in YYYY-MM-DD format.
var mercuryRetrogradePeriods = [][2]string{
	{"2025-03-15", "2025-04-07"},
	{"2025-07-18", "2025-08-11"},
	{"2025-11-09", "2025-11-29"},
	{"2026-03-15", "2026-04-07"},
	{"2026-07-17", "2026-08-11"},
	{"2026-11-11", "2026-12-01"},
	{"2027-03-12", "2027-04-04"},
	{"2027-07-13", "2027-08-06"},
	{"2027-11-05", "2027-11-25"},
}

// TODO: Implement ScoreMercury.
// Check if today (time.Now()) falls within any of the retrograde periods above.
// Hint: parse each string with time.Parse("2006-01-02", s) — that's Go's reference date format.
// Return -20 and a dramatic reason if in retrograde, else 0 and a reassuring reason.
func ScoreMercury() (int, string) {
	today := time.Now().Truncate(24 * time.Hour)
	for _, period := range mercuryRetrogradePeriods {
		start, _ := time.Parse("2006-01-02", period[0])
		end, _ := time.Parse("2006-01-02", period[1])
		if today.After(start) && today.Before(end) {
			return -20, "Mercury is in retrograde! Proceed with caution."
		}
	}
	return 0, "Mercury is not in retrograde. You're good to go!"
}