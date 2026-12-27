// Solve 9x9 Sudoku using bit masks and minimum-remaining-values search.
package main

import (
	"flag"
	"fmt"
	"io"
	"math/bits"
	"os"
	"unicode"
)

type board [81]int

func parseBoard(text string) (board, error) {
	var result board
	index := 0
	for _, symbol := range text {
		if unicode.IsSpace(symbol) {
			continue
		}
		if index >= len(result) || (symbol != '.' && (symbol < '0' || symbol > '9')) {
			return board{}, fmt.Errorf("use exactly 81 digits or dots; whitespace is ignored")
		}
		if symbol != '.' {
			result[index] = int(symbol - '0')
		}
		index++
	}
	if index != 81 {
		return board{}, fmt.Errorf("expected 81 cells, got %d", index)
	}
	return result, nil
}

func solve(grid board) (board, int, error) {
	var rows, columns, boxes [9]int
	for index, digit := range grid {
		if digit == 0 {
			continue
		}
		if digit < 1 || digit > 9 {
			return board{}, 0, fmt.Errorf("invalid digit")
		}
		row, column := index/9, index%9
		box := row/3*3 + column/3
		bit := 1 << digit
		if (rows[row]|columns[column]|boxes[box])&bit != 0 {
			return board{}, 0, fmt.Errorf("conflicting given digit at row %d, column %d", row+1, column+1)
		}
		rows[row] |= bit
		columns[column] |= bit
		boxes[box] |= bit
	}
	var first board
	count := 0
	var search func()
	search = func() {
		if count >= 2 {
			return
		}
		best, candidates, smallest := -1, 0, 10
		for index, digit := range grid {
			if digit != 0 {
				continue
			}
			row, column := index/9, index%9
			mask := ^(rows[row] | columns[column] | boxes[row/3*3+column/3]) & 0x3fe
			number := bits.OnesCount(uint(mask))
			if number == 0 {
				return
			}
			if number < smallest {
				best, candidates, smallest = index, mask, number
			}
		}
		if best == -1 {
			count++
			if count == 1 {
				first = grid
			}
			return
		}
		row, column := best/9, best%9
		box := row/3*3 + column/3
		for mask := candidates; mask != 0 && count < 2; mask &= mask - 1 {
			bit := mask & -mask
			grid[best] = bits.TrailingZeros(uint(bit))
			rows[row] |= bit
			columns[column] |= bit
			boxes[box] |= bit
			search()
			rows[row] &^= bit
			columns[column] &^= bit
			boxes[box] &^= bit
			grid[best] = 0
		}
	}
	search()
	return first, count, nil
}

func run() error {
	text := flag.String("grid", "", "81 digits/dots; 0 or . means empty")
	path := flag.String("file", "", "read grid from a text file instead")
	flag.Parse()
	if flag.NArg() != 0 || (*text == "") == (*path == "") {
		return fmt.Errorf("provide exactly one of -grid TEXT or -file PATH")
	}
	if *path != "" {
		file, err := os.Open(*path)
		if err != nil {
			return err
		}
		defer file.Close()
		data, err := io.ReadAll(io.LimitReader(file, 4097))
		if err != nil {
			return err
		}
		if len(data) > 4096 {
			return fmt.Errorf("grid file exceeds 4096 bytes")
		}
		*text = string(data)
	}
	grid, err := parseBoard(*text)
	if err != nil {
		return err
	}
	solution, count, err := solve(grid)
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf("this grid has no solution")
	}
	if count == 1 {
		fmt.Println("Solutions: unique")
	} else {
		fmt.Println("Solutions: multiple (showing one)")
	}
	for row := 0; row < 9; row++ {
		if row > 0 && row%3 == 0 {
			fmt.Println("------+-------+------")
		}
		for column := 0; column < 9; column++ {
			if column > 0 && column%3 == 0 {
				fmt.Print("| ")
			}
			fmt.Print(solution[row*9+column])
			if column < 8 {
				fmt.Print(" ")
			}
		}
		fmt.Println()
	}
	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}
