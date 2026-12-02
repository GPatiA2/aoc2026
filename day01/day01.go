package main

import (
	"fmt"
	"log"
	"os"
	"slices"
	"sort"
	"strconv"
	"strings"
)

type Entrada struct {
	num int
	ocs int
}

func main() {
	f, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal(err)
	}

	filedata := string(f)
	lineas := strings.Split(strings.TrimSpace(filedata), "\n")
	var apariciones map[int]int = make(map[int]int)
	var i int = 0
	for i < len(lineas) {
		var lineaclean string = strings.TrimSpace(lineas[i])
		var num, _ = strconv.Atoi(lineaclean)
		apariciones[num]++
		i++
	}

	var lista []Entrada
	// Equivalente al for X in L de python
	for clave, valor := range apariciones {
		lista = append(lista, Entrada{num: clave, ocs: valor})
	}

	sort.Slice(lista, func(i, j int) bool {
		// Devolvemos true si el i va antes que el j
		return lista[i].ocs > lista[j].ocs
	})

	var res int = lista[0].num * lista[1].num * lista[2].num
	fmt.Println("El resultado de parte1 es: ", res)

	// Parte 2: producto de los tres numeros con menos apariciones
	// a) Mirar los 3 últimos elementos de la lista ordenada
	var res2a int = lista[len(lista)-1].num * lista[len(lista)-2].num * lista[len(lista)-3].num
	fmt.Println("El resultado de parte2 es: ", res2a)

	// b) Volver a ordenar la lista con SortFunc
	slices.SortFunc(lista, func(a, b Entrada) int {
		// Devuelve un numero negativo si a va antes que b
		if a.ocs < b.ocs {
			return -1
		} else if a.ocs > b.ocs {
			// Numero positivo si a va despues que b
			return 1
		} else {
			// 0 si empate
			return 0
		}
	})

	var res2b int = lista[0].num * lista[1].num * lista[2].num
	fmt.Println("El resultado de parte2 es: ", res2b)

}
