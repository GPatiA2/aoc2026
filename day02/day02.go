package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func cuenta_pasos(program string) int {
	waypoints := "roygbv"
	mapa_waypoints := make(map[string]int)
	for i := 0; i < len(waypoints); i++ {
		mapa_waypoints[string(waypoints[i])] = i
	}

	var mat_pasos [6][6]int
	for i := 0; i < 6; i++ {
		for j := 0; j < 6; j++ {
			if j > i {
				mat_pasos[i][j] = j - i
			} else if j < i {
				mat_pasos[i][j] = 6 - i + j
			} else {
				mat_pasos[i][j] = 6
			}
		}
	}

	var pasos_total int = 0
	var puntero_waypoints int = 0
	for i := 0; i < len(program); i++ {
		ind_from := mapa_waypoints[string(waypoints[puntero_waypoints])]
		ind_to := mapa_waypoints[string(program[i])]
		pasos_total += mat_pasos[ind_from][ind_to]
		puntero_waypoints += mat_pasos[ind_from][ind_to]
		puntero_waypoints = puntero_waypoints % 6
		//fmt.Println("Paso ", i, " puntero_waypoints: ", puntero_waypoints, "==", string(waypoints[ind_from]), " puntero_programa: ", i, " == ", string(waypoints[ind_to]),
		//	" pasos_total: ", pasos_total)
	}

	return pasos_total
}

func cuenta_pasos2(program string) int {
	waypoints := "roygbv"
	mapa_waypoints := make(map[string]int)
	for i := 0; i < len(waypoints); i++ {
		mapa_waypoints[string(waypoints[i])] = i
	}

	var mat_pasos [6][6]int
	for i := 0; i < 6; i++ {
		for j := 0; j < 6; j++ {
			if j > i {
				mat_pasos[i][j] = j - i
			} else if j < i {
				mat_pasos[i][j] = 6 - i + j
			} else {
				mat_pasos[i][j] = 6
			}
		}
	}

	// Marca de los simbolos del programa que ya he usado
	var used_idxs []bool = make([]bool, len(program))
	var pasos_total int = 0
	var puntero_waypoints int = 0
	for i := 0; i < len(program); i++ {

		ind_from := mapa_waypoints[string(waypoints[puntero_waypoints])]

		// Mejor simbolo del mapa que aun no he usado
		mejor_pos := -1
		// Color correspondiente al mejor simbolo del mapa sin usar
		mejor_color := -1
		for j := 0; j < len(program); j++ {
			if used_idxs[j] {
				continue
			}
			color_j := mapa_waypoints[string(program[j])]
			if mejor_pos == -1 || mat_pasos[ind_from][color_j] > mat_pasos[ind_from][mejor_color] {
				mejor_pos = j
				mejor_color = color_j
			}
		}
		if mejor_pos == -1 {
			fmt.Println("Error: No hay waypoint disponible para el paso ", i, " puntero_waypoints: ", puntero_waypoints, "==", string(waypoints[ind_from]), " pasos_total: ", pasos_total)
			return -1
		}

		pasos_total += mat_pasos[ind_from][mejor_color]
		puntero_waypoints += mat_pasos[ind_from][mejor_color]
		puntero_waypoints = puntero_waypoints % 6
		used_idxs[mejor_pos] = true
		//fmt.Println("Paso ", i, " puntero_waypoints: ", puntero_waypoints, "==", string(waypoints[ind_from]), " puntero_programa: ", i, " == ", string(waypoints[ind_to]),
		//	" pasos_total: ", pasos_total)
	}

	return pasos_total
}

func main() {
	fmt.Println("Hello, World!")
	//waypoints := "roygbv"

	handler, err := os.Open("input.txt")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer handler.Close()

	program_og := ""
	program_og = "obbvb"
	fmt.Println("Programa a ejecutar: ", program_og, " pasos totales: ", cuenta_pasos(program_og))
	program_og = "roygbv"
	fmt.Println("Programa a ejecutar: ", program_og, " pasos totales: ", cuenta_pasos(program_og))
	program_og = "vbgyor"
	fmt.Println("Programa a ejecutar: ", program_og, " pasos totales: ", cuenta_pasos(program_og))
	program_og = "vvvvvv"
	fmt.Println("Programa a ejecutar: ", program_og, " pasos totales: ", cuenta_pasos(program_og))

	scanner := bufio.NewReader(handler)
	program_input, line_error := scanner.ReadString('\n')
	if line_error != nil {
		fmt.Println(line_error)
		return
	}
	program_input = strings.TrimRight(program_input, "\r\n")
	fmt.Println(program_input)

	fmt.Println("part1: La solucion final es : ", cuenta_pasos(program_input))

	program_og = "obbvb"
	fmt.Println("2- Programa a ejecutar: ", program_og, " pasos totales: ", cuenta_pasos2(program_og))
	program_og = "roygbv"
	fmt.Println("2- Programa a ejecutar: ", program_og, " pasos totales: ", cuenta_pasos2(program_og))
	program_og = "vbgyor"
	fmt.Println("2- Programa a ejecutar: ", program_og, " pasos totales: ", cuenta_pasos2(program_og))
	program_og = "vvvvvv"
	fmt.Println("2- Programa a ejecutar: ", program_og, " pasos totales: ", cuenta_pasos2(program_og))

	fmt.Println("part2: La solucion final es : ", cuenta_pasos2(program_input))
}
