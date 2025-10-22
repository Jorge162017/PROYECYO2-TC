/*
---------------------------------------------------------
Proyecto 2 - Teoría de la Computación
Autor: Jorge Lopez 221038
Archivo: main.go
Fecha: 19 - 10 - 2025

Descripción:
Este archivo representa el punto de entrada principal del
programa "Verificador de Frases", el cual permite determinar
si una oración es gramaticalmente válida de acuerdo con una
gramática libre de contexto (CFG) cargada desde el archivo
`input.txt`.

El programa realiza las siguientes etapas:
1. Lee la gramática desde `input.txt` mediante la función
   `readFile` definida en `utils.go`.
2. Procesa las reglas para construir la estructura `Grammar`,
   que almacena producciones, símbolos terminales y el símbolo
   inicial.
3. Convierte la gramática a su equivalente en Forma Normal de
   Chomsky (CNF) utilizando la función `from_cfg_to_cnf` del
   archivo `cfgToCnf.go`.
4. Solicita al usuario ingresar una frase a verificar.
5. Aplica el algoritmo CYK (implementado en `cyk.go`) para
   analizar la frase y determinar si cumple con la gramática.
6. Si la frase es aceptada, genera el árbol sintáctico
   correspondiente con `generateParseTree` y lo guarda en
   formato JSON mediante `saveTreeAsJSON`.

Funciones principales:
- main():
    Controla todo el flujo del programa, desde la lectura de
    la gramática hasta la verificación y generación del árbol
    de análisis sintáctico.

Estructuras:
- type Grammar:
    Estructura que contiene las producciones de la gramática,
    el símbolo inicial y el conjunto de terminales detectados.

---------------------------------------------------------
*/

package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type Grammar struct {
	Productions map[string][][]string
	Initial     string
	Terminals   map[string]struct{}
}

func main() {
	fmt.Println("\n════════════════════════════════════════")
	fmt.Println("✨ Bienvenido al Verificador de Frases ✨")
	fmt.Println("════════════════════════════════════════")

	// Leer la gramática desde el archivo
	grammarFile := "input.txt"
	data := readFile(grammarFile)

	fmt.Println("📖  Procesando reglas de la gramática desde el archivo...")

	// Procesar las reglas leídas desde el archivo
	rules := make(map[string][][]string)
	for _, line := range data {
		first, rest, separatorFound := strings.Cut(line, "->")
		if !separatorFound {
			fmt.Fprintf(os.Stdout, "⚠️  Regla \"%s\" tiene formato inválido. Recuerda agregar '->'\n", line)
			continue
		}

		first = strings.TrimSpace(first)
		rest = strings.TrimSpace(rest)

		_, hasKey := rules[first]
		if !hasKey {
			rules[first] = [][]string{}
		}

		transitions := strings.Split(rest, "|")
		for _, transition := range transitions {
			trimmed := strings.TrimSpace(transition)
			states := strings.Split(trimmed, " ")
			rules[first] = append(rules[first], states)
			fmt.Fprintf(os.Stdout, "✅  Agregando regla: %s -> %s\n", first, trimmed)
		}
	}

	// Crear la estructura Grammar
	terminals := map[string]struct{}{}
	for _, transitions := range rules {
		for _, states := range transitions {
			for _, state := range states {
				if _, notTerminal := rules[state]; notTerminal {
					continue
				}
				terminals[state] = struct{}{}
			}
		}
	}

	grammar := Grammar{
		Productions: rules,
		Terminals:   terminals,
		Initial:     "S", // Simbolo inicial por defecto
	}

	// Convertir la gramática a CNF
	chomsky := from_cfg_to_cnf(&grammar)
	fmt.Printf("🚀 CNF final: %v\n", chomsky)

	// Pedir al usuario que ingrese una frase
	fmt.Println("\n💬 Ingrese la frase que desea verificar:")
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	sentence := strings.Split(scanner.Text(), " ")

	// Aplicar el algoritmo CYK
	accepted, table := cykParse(chomsky.Productions, sentence)
	if accepted {
		fmt.Println("✅ La frase es aceptada.")
		tree := generateParseTree(table, chomsky.Productions, sentence, chomsky.Initial)
		printTree(tree, 0)

		// Guardar el árbol como un archivo JSON
		jsonPath := "output/tree.json"
		if err := saveTreeAsJSON(tree, jsonPath); err != nil {
			fmt.Printf("⚠️  Error al guardar el árbol en JSON: %v\n", err)
		} else {
			fmt.Printf("🌳 Árbol guardado correctamente en: %s\n", jsonPath)
		}
	} else {
		fmt.Println("❌ La frase no es aceptada.")
	}
	fmt.Println("════════════════════════════════════════")
}
