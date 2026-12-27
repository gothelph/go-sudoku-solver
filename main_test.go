package main

import "testing"

const puzzle = "530070000600195000098000060800060003400803001700020006060000280000419005000080079"
const answer = "534678912672195348198342567859761423426853791713924856961537284287419635345286179"

func TestUniqueSolution(t *testing.T) {
	grid, _ := parseBoard(puzzle)
	want, _ := parseBoard(answer)
	got, count, err := solve(grid)
	if err != nil || count != 1 || got != want {
		t.Fatalf("solution mismatch: count=%d err=%v", count, err)
	}
}

func TestConflictsAndNoSolution(t *testing.T) {
	grid, _ := parseBoard(puzzle)
	grid[2] = 5
	if _, _, err := solve(grid); err == nil {
		t.Fatal("conflicting givens accepted")
	}
	grid, _ = parseBoard(puzzle)
	grid[2] = 1
	if _, count, err := solve(grid); err != nil || count != 0 {
		t.Fatalf("expected consistent but impossible puzzle: %d %v", count, err)
	}
}

func TestMultipleSolutions(t *testing.T) {
	_, count, err := solve(board{})
	if err != nil || count != 2 {
		t.Fatalf("expected detection of multiple solutions: %d %v", count, err)
	}
}

func TestParse(t *testing.T) {
	if _, err := parseBoard("123"); err == nil {
		t.Fatal("short input accepted")
	}
	if _, err := parseBoard(puzzle + "x"); err == nil {
		t.Fatal("extra input accepted")
	}
	if _, err := parseBoard("\n" + puzzle + "\n"); err != nil {
		t.Fatal(err)
	}
}
