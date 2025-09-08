package main

import (
	"fmt"
	"time"
)

func printer(){
	for i:=0;i<=10;i++ {
		fmt.Println("in goroutine:",i)
		time.Sleep(500 * time.Millisecond)
	}
}
func testroutine() {
	go printer()

	for i:=0;i<=5;i++ {
		fmt.Println("in main:",i)
		time.Sleep(500 * time.Millisecond)
	}
}
