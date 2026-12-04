package main

import (
    "fmt"
    "log"
    "os"
    )

func assert(condition bool, message string) {
	if ! condition {
		fmt.Println("Assert failure!")
		log.Panic(message)
		panic(message)
		}
	}

func read_input(filename string) (line string, err error) {
	result, err := os.ReadFile(filename)
	if err != nil {
		return "", err
		}
	return string(result), nil
	}


func get_automat() map[string] int {
    result := map[string] int {
        "rr": 6,
        "or": 5,
        "yr": 4,
        "gr": 3,
        "br": 2,
        "vr": 1,

        "ro": 1,
        "oo": 6,
        "yo": 5,
        "go": 4,
        "bo": 3,
        "vo": 2,

        "ry": 2,
        "oy": 1,
        "yy": 6,
        "gy": 5,
        "by": 4,
        "vy": 3,

        "rg": 3,
        "og": 2,
        "yg": 1,
        "gg": 6,
        "bg": 5,
        "vg": 4,

        "rb": 4,
        "ob": 3,
        "yb": 2,
        "gb": 1,
        "bb": 6,
        "vb": 5,

        "rv": 5,
        "ov": 4,
        "yv": 3,
        "gv": 2,
        "bv": 1,
        "vv": 6,
        }
    return result
}

func solve(filename string) int {
    instructions, err := read_input(filename)
    assert(err == nil, "Error al leer el fichero de entrada")
    automat := get_automat()
    acc := 0
    first := byte('r')
    for _, second := range instructions {
        var key string = string(first) + string(second)
        acc += automat[key]
        first = byte(second)
        }
    return acc
    }

func main() {
    fmt.Println("Advent of Code 2026 Day two part one")
    sol := solve(os.Args[1])
	fmt.Println("Sol:", sol)
}
