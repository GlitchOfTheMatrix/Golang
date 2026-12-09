package main

import (
	"fmt"
	"math"
	"math/rand"
)

func swap(x, y string) (string, string) {
	return y, x
}

func main() {
	fmt.Println("My fav number is: ", rand.Intn(9))
	fmt.Println("My fav number is: ", math.Pi)

	a, b := swap("World", "Hello")

	fmt.Println(a, b)
}
