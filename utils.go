/*
---------------------------------------------------------
Proyecto 2 - Teoría de la Computación
Autor: Jorge Lopez 221038
Archivo: utils.go
Fecha: 19 - 10 - 2025

Descripción:
Este archivo contiene funciones auxiliares utilizadas por el
programa principal. En particular, incluye la función `readFile`,
encargada de leer un archivo de texto línea por línea y devolver
su contenido como un slice (lista) de cadenas.

La función se utiliza para cargar las reglas de la gramática
desde el archivo `input.txt`, eliminando espacios innecesarios y
líneas vacías antes de procesarlas en la conversión a Forma Normal
de Chomsky (CNF) y en el análisis mediante el algoritmo CYK.

Función principal:
- readFile(fileName string) []string
    Lee el archivo indicado y devuelve un slice con las líneas
    válidas para su posterior uso en el procesamiento de la
    gramática.

---------------------------------------------------------
*/

package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// readFile lee un archivo línea por línea y devuelve un slice de cadenas de texto.
func readFile(fileName string) []string {
	file, err := os.Open(fileName)
	if err != nil {
		fmt.Println("Error al abrir el archivo:", err)
		os.Exit(1)
	}
	defer file.Close()

	var data []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" {
			data = append(data, line)
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Error al leer el archivo:", err)
		os.Exit(1)
	}

	return data
}
