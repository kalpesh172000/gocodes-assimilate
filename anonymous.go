package main

import "fmt"

type BinOp func(int, int) int

func apply(op BinOp, a, b int) int { return op(a, b) }

func ano() {
	add := func(a, b int) int { return a + b }
	sub := func(a, b int) int { return a - b }
	fmt.Println(apply(add, 5, 6))
	fmt.Println(apply(sub, 9, 6))
}
