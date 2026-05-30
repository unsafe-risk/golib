package main

import (
	"fmt"

	genericsexperiment "github.com/unsafe-risk/golib/internal/generics-experiment"
)

func main() {
	fmt.Println("=== Testing Generic Methods in Go (gotip 1.27-dev, May 2026) ===")
	genericsexperiment.Demo()
	fmt.Println()

	fmt.Println("=== Interface interaction tests ===")
	genericsexperiment.InterfaceExperiment()
	genericsexperiment.CheckInterfaceSatisfaction()
	fmt.Println("All interface tests passed.")

	fmt.Println()
	fmt.Println("=== Advanced usage ===")
	genericsexperiment.GenericMethodExpression()
	genericsexperiment.GenericContextDemo()
	genericsexperiment.ContainerGenericMethodDemo()
	fmt.Println("Advanced tests done.")
}