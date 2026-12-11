package main

import (
	"fmt"
	"loanapp/loan"
)

func main() {
	defer fmt.Println("done (deferred 1)")
	defer fmt.Println("closing report (deferred 2)")

	var periods = []int{14, 0, -3, 45}
	var i int
	for i = 0; i < len(periods); i++ {
		var days int = periods[i]
		var ok bool
		var msg string
		ok, msg = loan.ValidatePeriod(days)
		fmt.Println(i+1, "|", days, "days -> valid:", ok, "|", msg)
	}

	var reader string = "teacher"
	switch reader {
	case "student":
		fmt.Println("limit: 14 days")
	case "teacher":
		fmt.Println("limit: 30 days")
	default:
		fmt.Println("limit: 7 days")
	}
}
