package array

import (
	"fmt"
)

func Array() {
	// arr1 := []int{3, 5, 6, 8, 5, 9}

	// for _, value := range arr1 {
	// 	fmt.Print(value, " ")
	// }
	students := []string{"jeff", "kamau", "john", "peter"}

	for _, names := range students {
		fmt.Printf("name of the student is %v", names)
	}
}
