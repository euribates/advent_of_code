package main

import (
    "fmt"
    )

func alfa(instructions string) int {
    automat := map[string] int {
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
    fmt.Println(len(automat))
    length := len(instructions)
    acc := 0
    first := byte('r')
    for i := 0; i < length; i++ {
        second := instructions[i]
        var key string = string(first) + string(second)
        acc += automat[key]
        first = second
        }
    return acc
    }

func main() {
    fmt.Println("Advent of Code 2026 / Day 2")
    fmt.Println("obbvb", " → ", alfa("obbvb"))
    fmt.Println("roygbv", " → ", alfa("roygbv"))
    fmt.Println("vbgyor", " → ", alfa("vbgyor"))
    fmt.Println("vvvvvv", " → ", alfa("vvvvvv"))
    fmt.Println("gogvbvbrgbbrrovogvgovgoboobbooogrvogoovbgvvrbbgbgoovrbbvgobgrgbgrvorbovvbbbbbvobgrovoggbvogbgvggggorovbggbogovrrrogvbroovgvoobbgbgoobbggvbgoooggooboobgoorrrovobgbrvogvoggrbogrbovboooborvggvovrbobvooobvbgorobrbgvgobbogbbvvbooobooggobggobovoogvogobobbggbbbbobbbvboovrobrrvgovgrggobvvobrbvvvorbobvoboovrgrobvvoobvbrrbobvooobobovobrovobvvrbbbgvbbrvrovbobgrgvovoobrovrboogggvbboobbvgbbobrvvvorgooogbbggbbrggovgbrrvvrboggbbrbrrvovrbggogvvvvooogobovvggvrboggrgbrbogrvggbbbbbrroogobbgbovrbovovbboggboborbvrvrbgoobbbbobrbvvvgvrbvrvrgbvoobvvvvvbgvbbvbobvgbgvoroborrborrbrbgvobgobrborogbovrorgvgobogvrbvgvbbvgbvorogvobbggbrogooboobrgrbovvbbovgbbrrbgogoorrgbvovvogovogvbggggbbbvogobbgoorbvgvbvrvbbrgggbbrgvoovvgobbbvbogbvbovrgooboogvvbrbovoggrbooogrorgogbrgorrrorvovoovovoogrbgbgvbbbvrvgvobbbvrbgobboovrgvbooooovgboorogbbbbrrvgvgovbogroggbooorvvooovbboobrbbvoobrgbobovvvobooboogbrvvbbbrogrbobrggvborbbogboovoovbovrrobgovgbbbbrbvgrroobovbbrrboorvogobvoovrbbobbgbovbogbgovbrobrgooogrgrbrvvvgobbggorggvrobvgbbvvooogoovrbbvoogvooorv", " → ", alfa("gogvbvbrgbbrrovogvgovgoboobbooogrvogoovbgvvrbbgbgoovrbbvgobgrgbgrvorbovvbbbbbvobgrovoggbvogbgvggggorovbggbogovrrrogvbroovgvoobbgbgoobbggvbgoooggooboobgoorrrovobgbrvogvoggrbogrbovboooborvggvovrbobvooobvbgorobrbgvgobbogbbvvbooobooggobggobovoogvogobobbggbbbbobbbvboovrobrrvgovgrggobvvobrbvvvorbobvoboovrgrobvvoobvbrrbobvooobobovobrovobvvrbbbgvbbrvrovbobgrgvovoobrovrboogggvbboobbvgbbobrvvvorgooogbbggbbrggovgbrrvvrboggbbrbrrvovrbggogvvvvooogobovvggvrboggrgbrbogrvggbbbbbrroogobbgbovrbovovbboggboborbvrvrbgoobbbbobrbvvvgvrbvrvrgbvoobvvvvvbgvbbvbobvgbgvoroborrborrbrbgvobgobrborogbovrorgvgobogvrbvgvbbvgbvorogvobbggbrogooboobrgrbovvbbovgbbrrbgogoorrgbvovvogovogvbggggbbbvogobbgoorbvgvbvrvbbrgggbbrgvoovvgobbbvbogbvbovrgooboogvvbrbovoggrbooogrorgogbrgorrrorvovoovovoogrbgbgvbbbvrvgvobbbvrbgobboovrgvbooooovgboorogbbbbrrvgvgovbogroggbooorvvooovbboobrbbvoobrgbobovvvobooboogbrvvbbbrogrbobrggvborbbogboovoovbovrrobgovgbbbbrbvgrroobovbbrrboorvogobvoovrbbobbgbovbogbgovbrobrgooogrgrbrvvvgobbggorggvrobvgbbvvooogoovrbbvoogvooorv"))
    }
