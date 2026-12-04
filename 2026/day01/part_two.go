package main

import (
	"fmt"
	"os"
	"bufio"
	"log"
	"sort"
    "maps"
    "slices"
	"strconv"
)


func assert(condition bool, message string) {
	if ! condition {
		fmt.Println("Assert failure!")
		log.Panic(message)
		panic(message)
		}
	}

func read_input(filename string) (map[int64]int, error) {
    var result = map[int64]int {}
	file, err := os.Open(filename)
	if err != nil {
		log.Fatal("Imposible abrir el fichero de datos")
		return result, err
		}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		value, err := strconv.ParseInt(scanner.Text(), 10, 64)
        if err != nil {
            return result, err
            }
		result[value]++
	}
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
        return result, err
	}
    return result, nil
}

func main () {
    fmt.Println("AUC 2026 - Day one part two")
    	
    counter, err := read_input(os.Args[1])
    assert(err == nil, "Error al leer la entrada")
    keys := slices.Collect(maps.Keys(counter))
	sort.SliceStable(keys, func(i, j int) bool {
		return counter[keys[i]] < counter[keys[j]]
	})
    sol := keys[0] * keys[1] * keys[2]
	fmt.Println("Sol:", sol)
}
