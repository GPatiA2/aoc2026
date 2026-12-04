package main

import (
	"bufio"
	"fmt"
	"os"
)

func resuelveLinea(line string) int {

	var letras_posiciones map[rune][]int = map[rune][]int{}
	for i := 0; i < len(line); i++ {
		if rune(line[i]) != '?' {
			letras_posiciones[rune(line[i])] = append(letras_posiciones[rune(line[i])], i)
		}
	}

	var found bool = false
	var n_instrucciones int = len(letras_posiciones)
	if n_instrucciones == 0 {
		n_instrucciones = 1
		found = true
	}
	for n_instrucciones < len(line) && !found {
		var indices_letras map[int]map[rune]bool = map[int]map[rune]bool{}
		var valida bool = true
		// Para cada letra
		for letra, posiciones_letra := range letras_posiciones {
			// Miro las posiciones en las que aparece en el patron original
			for j := 0; j < len(posiciones_letra); j++ {
				// Miro el modulo de cada una de esas posiciones
				dest_pos := posiciones_letra[j] % n_instrucciones

				// Si ese modulo no tiene ninguna letra asignada, genero una asignacion vacia y añado esta letra
				_, exists := indices_letras[dest_pos]
				if !exists {
					indices_letras[dest_pos] = map[rune]bool{}
					indices_letras[dest_pos][letra] = true
				} else {
					// Si ya tiene una letra asignada, esta longitud solo me sirve si la que hay es la misma que quiero añadir
					valor, _ := indices_letras[dest_pos][letra]
					valida = valida && valor
				}

			}
		}
		found = valida
		if !found {
			n_instrucciones++
		}
	}

	fmt.Println("La linea es:", line)
	fmt.Println("Instrucciones para la linea:", n_instrucciones)
	fmt.Println("===")
	return n_instrucciones
}

/*
Nota sobre el problema:

Se pide buscar la longitud mínima de un patrón que al repetirse genere un resultado que case con la cadena original.
Ejemplos:
	rgbrgbrgbrgbr -> 3 porque al repetir rgb 5 veces ya tengo la cadena original (no pasa nada porque sobren)
	?rv -> 2 porque al repetir vr 2 veces ya tengo vrv que encaja con ?rv

No necesito generar el patrón correcto, solo necesito calcular la longitud

La idea es que la impresora con instrucción C de longitud L produce C[i % L] en la posición i.
Por tanto, dos posiciones i y j del barcode con i % L == j % L deben producir el mismo carácter.
Si ambas son no-? y distintas, hay conflicto y L no es válido.
Si no hay ningún conflicto para un L dado, siempre podemos construir una C válida:
para cada posición p en [0, L), asignamos cualquier carácter no-? que caiga ahí (o cualquiera si todos son ?).
El mínimo L sin conflictos es la respuesta.

*/

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}
	defer file.Close()

	var todaslineas string = ""
	var instrucciones int = 0
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		instrucciones += resuelveLinea(line)
		todaslineas += line
	}

	fmt.Println("Total instrucciones:", instrucciones)

	instrucciones2 := resuelveLinea(todaslineas)
	fmt.Println("Total instrucciones de todas las lineas:", instrucciones2)

	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading file:", err)
	}
}
