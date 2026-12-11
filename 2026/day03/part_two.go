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

type Vector2D struct {
	x int
	y int
}

func (v Vector2D) String() string {
	return fmt.Sprintf("Vector2D(%d, %d)", v.x, v.y)
}

func (origin Vector2D) Add(delta Vector2D) Vector2D {
	x := origin.x + delta.x
	y := origin.y + delta.y
	return Vector2D{x, y}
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

func makeVector2D(x int, y int) Vector2D {
    return Vector2D{x, y}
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

func get_all_squares(v Vector2D, step int, steps int) (Vector2D, Vector2D, Vector2D) {
	v1 := v.Add(makeVector2D(steps - step, step))
	v2 := v.Add(makeVector2D(-step, steps - step))
	v3 := v.Add(makeVector2D(steps - 2 * step, steps))
	return v1, v2, v3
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
                //fmt.Printf("Encontrado posible árbol en %d,%d\n", x, y)
                for delta := 1; delta < plane.width; delta++ {
					steps := delta
					origin := makeVector2D(x, y)
					for step :=0; step < steps; step++ {
						v1, v2, v3 := get_all_squares(origin, step, steps)
						if all(
							plane.get(v1.x, v1.y) == byte('#'),
							plane.get(v2.x, v2.y) == byte('#'),
							plane.get(v3.x, v3.y) == byte('#'),
						) {
							fmt.Printf("  - Encontrado uno en %s, %s, %s, %s\n!", origin, v1, v2, v3)
							acc++
						}
					}
                }
            }
        }
    }
    return acc
}
