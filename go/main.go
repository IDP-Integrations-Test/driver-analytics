package main

import "fmt"

func calculateDriverScore(speed int, consistency int) float64 {
	return float64(speed)*0.7 + float64(consistency)*0.3
}

func main() {
	score := calculateDriverScore(85, 90)
	fmt.Println("Driver Score:", score)
}
