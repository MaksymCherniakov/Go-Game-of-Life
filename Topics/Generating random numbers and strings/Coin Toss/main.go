package main

import (
	"fmt"
	"math/rand"
)

func main() {
	var seed int64
	fmt.Scanln(&seed)
	rand.Seed(seed)

	result := rand.Float64()
	// put your code here
	if result > 0 && result <= 0.5 {
		fmt.Println("TAILS")
	} else if result > 0.5 && result <= 1 {
		fmt.Println("HEADS")
	} else {
		fmt.Println(result)
	}

}
