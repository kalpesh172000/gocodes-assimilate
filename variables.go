package main

import (
	"fmt"
)
func test() {
	var p [3]int = [3]int{1,2,3}
	var q [4]int = [4]int{1,2,3,4}
	fmt.Printf("type is %T and %T",p,q)
}
