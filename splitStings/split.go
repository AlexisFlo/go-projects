package main

import (
	"fmt"
	"strings"
)

func main() {
	var name string = "Alexander Supertramp"
	fmt.Printf("First name: %v\n", strings.Fields(name)[0])
	fmt.Printf("Surname: %v\n", strings.Fields(name)[1])
}
