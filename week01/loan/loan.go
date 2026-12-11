package loan

const MaxDays int = 30

func ValidatePeriod(days int) (bool, string) {
	var valid bool
	var message string

	if days < 0 {
		valid = false
		message = "period cannot be negative"
	} else if days == 0 {
		valid = false
		message = "period must be at least 1 day"
	} else if days > MaxDays {
		valid = false
		message = "period is longer than 30 days"
	} else {
		valid = true
		message = "ok"
	}

	return valid, message
}
