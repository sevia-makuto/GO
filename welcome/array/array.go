package array

import (
	"fmt"
)

func Array() {
	arr1 := []int{3, 5, 6, 8, 5, 9}

	for _, value := range arr1 {
		fmt.Print(value, " ")
	}
}
