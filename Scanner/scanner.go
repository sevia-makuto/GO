package scanner

import (
	"fmt"
)

func Show() {
	var temp float32
	fmt.Print("Enter a temperature value : ")
	fmt.Scanln(&temp)
	threshhold := 25

	if temp >= float32(threshhold) {
		fmt.Println("Fan is in starting mode")
	} else if temp <= float32(threshhold) {
		fmt.Println("Fan has stopped")

	} else {
		fmt.Println("no temperature reading")

	}

}
