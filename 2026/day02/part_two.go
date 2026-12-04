package main

import (
	"fmt"
	"os"
	"log"
    "strings"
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
	return strings.ReplaceAll(string(result), "\n", ""), nil
	}

type mark struct {
	char byte
	distance int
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

func get_distance(from_char byte, to_char byte) int {
    key := string(from_char) + string(to_char)
    automat := get_automat()
    result, exists := automat[key]
    assert(exists, "No encontré entradas para " + key)
    return result
    }


func get_marks(char byte) [6]mark {
	switch char {
	case byte('r'): return [6]mark {
		mark{'r', 6},
		mark{'o', 5},
		mark{'y', 4},
		mark{'g', 3},
		mark{'b', 2},
		mark{'v', 1},
		}
	case byte('o'): return [6]mark {
		mark{'r', 5},
		mark{'o', 6},
		mark{'y', 1},
		mark{'g', 2},
		mark{'b', 3},
		mark{'v', 4},
		}
	case byte('y'): return [6]mark {
		mark{'r', 4},
		mark{'o', 5},
		mark{'y', 6},
		mark{'g', 1},
		mark{'b', 2},
		mark{'v', 3},
		}
	case byte('g'): return [6]mark {
		mark{'r', 3},
		mark{'o', 4},
		mark{'y', 5},
		mark{'g', 6},
		mark{'b', 1},
		mark{'v', 2},
		}
	case byte('b'): return [6]mark {
		mark{'r', 2},
		mark{'o', 3},
		mark{'y', 4},
		mark{'g', 5},
		mark{'b', 6},
		mark{'v', 1},
		}
	case byte('v'): return [6]mark {
		mark{'r', 1},
		mark{'o', 2},
		mark{'y', 3},
		mark{'g', 4},
		mark{'b', 5},
		mark{'v', 6},
		}
	default: return [6]mark {
		mark{'r', 0},
		mark{'o', 0},
		mark{'y', 0},
		mark{'g', 0},
		mark{'b', 0},
		mark{'v', 0},
		}
	}
}

func find_candidates(instructions []byte) map [byte] int {
	var result = map [byte] int {}
	for index, char := range instructions {
        _, exists := result[char]
		if ! exists {
			result[char] = index
		}
	}
	return result
}

func printCandidates(candidates map [byte] int) {
    fmt.Println("--[ Candidates ]------------------------------------------") 
    for index, value := range candidates {
        fmt.Println(index, "character", string(index), "at", value)
    }
    fmt.Println("--[ End Candidates ]--------------------------------------") 
}

func best_alternative(char byte, alternatives map [byte] int) (byte, int) {
    var maximo int = 0
    var position int = -1
    var result byte = 0
    for next_char, index := range alternatives {
        distance := get_distance(char, next_char)
        if distance > maximo {
            maximo = distance
            position = index
            result = next_char
            }
        }
    return result, position
    }


func solve(instructions string) int {
    var waypoints = [] byte (instructions)
    var rearranged = make([] byte, 0, len(waypoints))
    char := byte('r')
    acc := 0
    for len(waypoints) > 0 {
        //fmt.Println("Waypoint [current] :", char, string(char))
        alternatives := find_candidates(waypoints)
        // printCandidates(alternatives)
        next_char, position := best_alternative(char, alternatives)
        //fmt.Println("Nos quedamos con", string(next_char), "en posicion", position)
        if next_char == 0 { // not found
            next_char = waypoints[0]
            waypoints = waypoints[1:]
        } else {
            next_char = waypoints[position]
            waypoints = append(waypoints[:position], waypoints[position + 1:]...)
        }
        acc += get_distance(char, next_char)
        rearranged = append(rearranged, next_char)
        //fmt.Println("Waypoints:", waypoints)
        //fmt.Println("Rearrange:", rearranged)
        char = next_char
        }
    return acc
    }



func main () {
    fmt.Println("AUC 2026 - Day two, part two")
	var filename string = os.Args[1]
	instructions, err := read_input(filename)
	if err != nil {
		log.Fatal("Imposible abrir el fichero de datos")
		}
	fmt.Println("instructions:", instructions);
	sol := solve(instructions)
	fmt.Println("Sol:", sol)

}
