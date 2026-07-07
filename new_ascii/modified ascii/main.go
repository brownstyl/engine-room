package main

import (
    "fmt"
    "strings"
)

func Validate(banner map[rune][]string) error {
    if banner == nil {
        return fmt.Errorf("Invalid character")
    }
    if len(banner) != 95 {
        return fmt.Errorf("invalid character")
    }
    for i := rune(32); i <= 126; i++ {
        lines, ok := banner[i]
        if !ok {
            return fmt.Errorf("Invalid charater")
        }
        if len(lines) != 8 {
            return fmt.Errorf("not enough lines")
        }
    }
    return nil
}

func MergeBanner(base map[rune][]string, Priority map[rune][]string) map[rune][]string {
    result := make(map[rune][]string)

    for k, v := range base {
        result[k] = v
    }
    for k, v := range Priority {
        result[k] = v
    }
    return result
}

func ArtRows(rows []string) []string {
    result := make([]string, len(rows))

    for i, row := range rows {
        result[i] = strings.TrimRight(row, " ")
    }
    return result
}

func padArt(rows []string, width int) []string {
    if width == 0 {
        out := make([]string, len(rows))
        copy(out, rows)
        return rows
    }
    out := make([]string, len(rows))

    for i, row := range rows {
        padding := width - len(rows)
        if padding > 0 {
            out[i] = strings.Repeat(" ", padding)
        } else {
            out[i] = row
        }
    }
    return out
}

// func Stack(top []string, bottom []string) []string {
//     return append(top, bottom...)
// }

// func StackAll(block [][]string) []string {
//     res := []string{}
//     for _, v := range block {
//         res = Stack(res, v)
//     }
//     return res
// }