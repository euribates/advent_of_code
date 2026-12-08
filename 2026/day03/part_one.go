package main

import (
    "fmt"
	"log"
	"os"
	"bufio"
    "strings"
)

func all(values ...bool) bool {
    for _, value := range(values) {
        if ! value {
            return false
        }
    }
    return true
}

func any(values ...bool) bool {
    for _, value := range(values) {
        if value {
            return true
        }
    }
    return false
}

type Plane struct {
    width int
    height int
    kernel [][]byte
    }

func (p  Plane) String() string {
    builder := strings.Builder{}
    title := fmt.Sprintf("Plane size is %d x %d\n", p.width, p.height)
    builder.WriteString(title)
    for y := 0; y < p.height; y++ {
        for x := 0; x < p.width; x++ {
            ch := p.get(x, y)
            builder.WriteString(string(ch))
        }
        builder.WriteString("\n")
    }
    return builder.String()
}

func (p Plane) get(x int, y int) byte {
    if any(
        x < 0, 
        x >= p.width,
        y < 0,
        y >= p.height,
    ) {
        return byte('.')
    }
    return p.kernel[y][x]
}

func read_input(filename string) (Plane) {
    var lines []string
    var width int = 0
    var height int = 0

	f, err := os.Open(filename)
    if err == nil { defer f.Close() } else { log.Fatal(err) }
    scanner := bufio.NewScanner(f)
    for scanner.Scan() {
		line := scanner.Text()
        lines = append(lines, line)
        width = len(line)
		height++
		}
    if err := scanner.Err(); err != nil { log.Fatal(err) }
    result := Plane{
        width: width,
        height: height,
        kernel: [][]byte {},
        }
    for _, line := range(lines) {
        items := []byte(line)
        result.kernel = append(result.kernel, items)
        }
    return result
	}

func main() {
	filename := os.Args[1]
	plane := read_input(filename)
    //fmt.Println(plane)
    sol := resolve(plane)
    fmt.Println("Part one sol:", sol)
}

func resolve(plane Plane) int {
    acc := 0
    for y := 0; y <= plane.height; y++ {
        for x := 0; x <= plane.width; x++ {
            if ch := plane.get(x, y); ch == '#' {
                //fmt.Printf("Encontrado árbol en %d,%d\n", x, y)
                for delta := 1; delta < plane.width; delta++ {
                    //fmt.Println("- delta:", delta)
                    //fmt.Println("  - En ", x+delta, y, "hay", string(plane.get(x+delta, y)))
                    //fmt.Println("  - En ", x, y+delta, "hay", string(plane.get(x, y+delta)))
                    //fmt.Println("  - En ", x+delta, y+delta, "hay", string(plane.get(x+delta, y+delta)))
                    if all(
                        plane.get(x + delta, y) == byte('#'),
                        plane.get(x, y + delta) == byte('#'),
                        plane.get(x + delta, y + delta) == byte('#'),
                    ) {
                        //fmt.Println("  - Encontrado!")
                        acc++
                    }
                }
            }
        }
    }
    return acc
}
