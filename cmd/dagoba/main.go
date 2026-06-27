package main

import (
	"fmt"
	"dagoba/internal/graph"
)

func main() {
	fmt.Println("Initializing Dagoba Graph Engine...")
	_ = graph.New()
}
