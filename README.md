# ✨ Proyecto 2 – Teoría de la Computación
**Verificador de Frases con Gramáticas Libres de Contexto y Algoritmo CYK**

**Autor:** Jorge Lopez 221038  
**Fecha:** 21 - 10 - 2025  
**Lenguaje:** Go (Golang)

---

## 📘 Descripción General

Este proyecto implementa un verificador de frases basado en una **Gramática Libre de Contexto (CFG)** y el **algoritmo CYK (Cocke–Younger–Kasami)**. El objetivo es determinar si una oración ingresada por el usuario puede ser generada por una gramática definida en el archivo `input.txt`.

El programa también genera un **árbol sintáctico (Parse Tree)** para las frases aceptadas y lo guarda en formato JSON, permitiendo su análisis o visualización posterior.

---

## 🧩 Funcionalidades Principales

* 📖 **Lectura de gramática:** carga y procesa las reglas definidas en `input.txt`.
* 🔄 **Conversión CFG → CNF:** transforma la gramática a Forma Normal de Chomsky, requisito para aplicar el algoritmo CYK.
* 🧠 **Análisis CYK:** ejecuta el algoritmo para verificar si una frase es gramaticalmente válida.
* 🌳 **Generación del árbol sintáctico:** crea un árbol que representa cómo la frase fue derivada según la gramática.
* 💾 **Exportación a JSON:** guarda el árbol generado en `output/tree.json`.
* ⏱️ **Medición de tiempo:** muestra cuánto tarda la ejecución del algoritmo CYK.

---

## ⚙️ Estructura del Proyecto
```
PROYECTO2-TC/
│
├── main.go               # Punto de entrada principal del programa
├── utils.go              # Funciones auxiliares (lectura de archivos)
├── cfgToCnf.go           # Conversión de CFG a Forma Normal de Chomsky (CNF)
├── cyk.go                # Implementación del algoritmo CYK
├── tree.go               # Construcción e impresión del árbol sintáctico
├── input.txt             # Archivo con las reglas de la gramática
├── output/
│   └── tree.json         # Archivo JSON con el árbol sintáctico generado
└── README.md             # Documentación del proyecto
```

---

## 🧱 Estructura de Archivos Importantes

### `input.txt`
Define la gramática base. Ejemplo:
```
S -> NP VP
NP -> Det N | he | she
VP -> V NP
Det -> the | a
N -> cat | dog | meat
V -> eats | cuts | drinks
```

### `tree.json`
Archivo generado automáticamente con la estructura del árbol sintáctico en formato JSON.

---

## 🚀 Ejecución del Proyecto

### 1. Instalar Go (si no lo tienes)
```bash
brew install go
```

### 2. Clonar o abrir el proyecto
```bash
cd ~/Desktop/PROYECTO2-TC
```

### 3. Ejecutar el programa
```bash
go run .
```

### 4. Ingresar una frase
Cuando aparezca el mensaje:
```
💬 Ingrese la frase que desea verificar:
```

Ejemplo:
```
the cat eats meat
```

### 5. Ver resultados
El programa mostrará:
* La tabla generada por el algoritmo CYK.
* Si la frase fue aceptada o rechazada.
* En caso afirmativo, generará el archivo `tree.json` con el árbol sintáctico.

---

## 🧠 Ejemplo de Ejecución
```
💬 Ingrese la frase que desea verificar:
the cat eats meat

🔍  Algoritmo CYK - Análisis de la frase
📝 Terminal encontrado: Det -> the
📝 Terminal encontrado: N -> cat
📝 Terminal encontrado: V -> eats
📝 Terminal encontrado: N -> meat
🔗 Combinando: NP -> Det N
🔗 Combinando: VP -> V NP
🔗 Combinando: S -> NP VP

✅ La frase es aceptada.
🌳 Árbol guardado correctamente en: output/tree.json
```

---

## 📦 Dependencias

Este proyecto no requiere librerías externas. Solo utiliza los paquetes estándar de Go:
* `fmt`
* `os`
* `strings`
* `bufio`
* `encoding/json`
* `time`
* `strconv`

---

## 🧾 Créditos

* Proyecto académico desarrollado para el curso **Teoría de la Computación**.
* Basado en la aplicación práctica del **algoritmo CYK** y la normalización de gramáticas a **CNF**.
* **Autor:** Jorge Lopez (221038)
* **Universidad del Valle de Guatemala**