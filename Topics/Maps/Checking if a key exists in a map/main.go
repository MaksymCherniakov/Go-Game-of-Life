package main

import "fmt"

func main() {
	// DO NOT delete the code block below!
	fruits := map[string]string{"pear": "🍐", "apple": "🍎", "banana": "🍌"}
	var key string
	fmt.Scanln(&key)

	// Write below the code to check if the input key exists in the map:
	// Try to use `ok` as the check variable name to follow the Go code style conventions!
	if val, ? := fruits[?]; ? {
		fmt.Println("The fruit", ?, ?, "is in the map")
		return
	}
	fmt.Println("The fruit", ?, "is not in the map")
}