package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	fmt.Println("Hello, World!")
	waypoints := "roygbv"

	handler, err := os.Open("input.txt")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer handler.Close()

	scanner := bufio.NewReader(handler)
	program, line_error := scanner.ReadString('\n')
	if line_error != nil {
		fmt.Println(line_error)
		return
	}
	fmt.Println(program)

	var mat_pasos [6][6]int
	for i := 0; i < 6; i++ {
		for j := 0; j < 6; j++ {
			if j > i {
				mat_pasos[i][j] = j - i
			} else if j < i {
				mat_pasos[i][j] = 6 - i - j
			} else {
				mat_pasos[i][j] = 6
			}
		}
	}

	fmt.Println(pasos)

}
