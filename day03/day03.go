package main

import (
	"bufio"
	"fmt"
	"os"
)

func resuelve(fichero string) int {
	var cuadrados int = 0
	handler, err := os.Open(fichero)
	if err != nil {
		fmt.Println("Error al abrir el archivo:", err)
		return 0
	}
	defer handler.Close()

	forest := []string{}
	scanner := bufio.NewReader(handler)

	for {
		line, _, err := scanner.ReadLine()
		if err != nil {
			break
		}
		forest = append(forest, string(line))
	}

	for i := 0; i < len(forest); i++ {
		for j := i + 1; j < len(forest); j++ {
			r1 := []rune(forest[i])
			r2 := []rune(forest[j])
			side := j - i
			var k int = 0
			for k < len(r1) {
				tl := r1[k] == '#'
				if !tl {
					k++
					continue
				}
				tr := k+side < len(r1) && r1[k+side] == '#'
				bl := k < len(r2) && r2[k] == '#'
				br := k+side < len(r2) && r2[k+side] == '#'
				if tl && tr && bl && br {
					cuadrados++
				}
				k++
			}
		}
	}
	return cuadrados
}

type punto struct {
	r, c int
}

func resuelve2(fichero string) int {
	handler, err := os.Open(fichero)
	if err != nil {
		fmt.Println("Error al abrir el archivo:", err)
		return 0
	}
	defer handler.Close()

	forest := []string{}
	scanner := bufio.NewReader(handler)

	for {
		line, _, err := scanner.ReadLine()
		if err != nil {
			break
		}
		forest = append(forest, string(line))
	}

	filas := len(forest)

	esArbol := func(r, c int) bool {
		return r >= 0 && r < filas && c >= 0 && c < len(forest[r]) && forest[r][c] == '#'
	}

	puntos := []punto{}
	for r := 0; r < filas; r++ {
		for c := 0; c < len(forest[r]); c++ {
			if forest[r][c] == '#' {
				puntos = append(puntos, punto{r, c})
			}
		}
	}

	direcciones := [2]punto{{0, 0}, {0, 0}}

	total := 0
	for i := 0; i < len(puntos); i++ {
		for j := i + 1; j < len(puntos); j++ {
			p1 := puntos[i]
			p2 := puntos[j]
			dr := p2.r - p1.r
			dc := p2.c - p1.c

			// Rotacion de 90 grados en sentido horario
			direcciones[0] = punto{dc, -dr}
			// Rotacion de 90 grados en sentido antihorario
			direcciones[1] = punto{-dc, dr}

			// Para cada sentido, calculo los 2 puntos que quedan y veo si son # validos
			for _, w := range direcciones {
				p3r, p3c := p2.r+w.r, p2.c+w.c
				p4r, p4c := p1.r+w.r, p1.c+w.c
				if esArbol(p3r, p3c) && esArbol(p4r, p4c) {
					total++
				}
			}
		}
	}

	return total / 4
}

func main() {

	for i := 1; i < 11; i++ {
		fichero := fmt.Sprintf("test0%d.txt", i)
		cuadrados := resuelve(fichero)
		fmt.Println("Cantidad de cuadrados encontrados en", fichero, ":", cuadrados)
	}

	cuadrados := resuelve("input.txt")
	fmt.Println("Cantidad de cuadrados encontrados en input.txt :", cuadrados)

	for i := 1; i < 11; i++ {
		fichero := fmt.Sprintf("test0%d.txt", i)
		cuadrados := resuelve2(fichero)
		fmt.Println("Cantidad de cuadrados encontrados en", fichero, ":", cuadrados)
	}

	cuadrados = resuelve2("input.txt")
	fmt.Println("Cantidad de cuadrados encontrados en input.txt :", cuadrados)

}
