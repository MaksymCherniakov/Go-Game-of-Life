package main

import (
	"fmt"
	"math/rand"
)

func main() {

	var n int

	repeatUpdate := 10

	var board [][]string

	if true {

		fmt.Scan(&n)

		board = make([][]string, n)

		for i := 0; i < n; i++ {
			board[i] = make([]string, n)
		}

		for i := 0; i < n; i++ {
			for j := 0; j < n; j++ {
				if rand.Intn(2) == 1 {
					board[i][j] = "O"
				} else {
					board[i][j] = " "
				}
			}
		}

	} else {

		n = 4
		repeatUpdate = 1

		board = make([][]string, n)

		for i := 0; i < n; i++ {
			board[i] = make([]string, n)
		}

		board[0] = []string{" ", "O", " ", "O"}
		board[1] = []string{"O", " ", "O", " "}
		board[2] = []string{" ", "O", "O", " "}
		board[3] = []string{"O", "O", " ", "O"}

	}

	for repeatVal := 0; repeatVal < repeatUpdate; repeatVal++ {

		newBoard := make([][]string, n)

		for k := 0; k < n; k++ {
			newBoard[k] = make([]string, n)
		}

		aliveCount := 0

		for i := 0; i < n; i++ {
			for j := 0; j < n; j++ {

				count := countAliveNeighbors(board, i, j, n)

				if board[i][j] == "O" {
					if count == 2 || count == 3 {
						newBoard[i][j] = "O"
						aliveCount++
					} else {
						newBoard[i][j] = " "
					}
				} else {
					if count == 3 {
						newBoard[i][j] = "O"
						aliveCount++
					} else {
						newBoard[i][j] = " "
					}
				}

			}
		}

		board = newBoard

		fmt.Printf("Generation #%d\n", repeatVal+1)
		fmt.Printf("Alive: %d\n", aliveCount)
		showBoard(board, n)

		//time.Sleep(500 * time.Millisecond)
		//fmt.Print("\033[H\033[2J")

	}

}

func countAliveNeighbors(board [][]string, row, colum, n int) int {

	count := 0

	for i := -1; i <= 1; i++ {

		for j := -1; j <= 1; j++ {

			if i == 0 && j == 0 {
				continue
			}

			neighborRow := (row + i + n) % n
			neighborCol := (colum + j + n) % n

			if board[neighborRow][neighborCol] == "O" {
				count++
			}

		}

	}

	return count

}

func showBoard(board [][]string, n int) {
	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			fmt.Print(board[i][j])
		}
		fmt.Println()
	}
}
