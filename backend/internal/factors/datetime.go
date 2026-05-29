package factors

import "time"

func ScoreDay() (int, string) {
	weekday := time.Now().Weekday() 
	switch weekday {
	case time.Friday:
		return -50, "Friday?! Are you insane? May as well break a mirror over your head while you're at it."
	case time.Thursday:
		return -20, "Thursday: It's Thursday... Are you sure you want to do this? Maybe wait until Monday?"
	case time.Wednesday:
		return 0, "Wednesday: It's Wednesday, my dude. Let's ship it!"
	case time.Tuesday:
		return 0, "Tuesday: Time for Tacos.... and deployments?."
	case time.Monday:
		return 10, "Monday: Ship it like it's Monday! (Because it is.)"
	default:
		return 0, "Weekend deployment? That's rough, buddy."
	}
}

func ScoreTime() (int, string) {
	hour := time.Now().Hour()
	switch {
	case hour >= 16:
		return -30, "It's after 4 PM... Are you trying to stay late?"
	case hour < 9:
		return -20, "It's before 9 AM. Did you even have your coffee yet?"
	case hour >= 10 && hour <= 14:
		return 20, "It's prime deployment time! Let's yeet this wheat."
	default:
		return 0, "Why is your company like this? Good luck, I guess."
	}
}
