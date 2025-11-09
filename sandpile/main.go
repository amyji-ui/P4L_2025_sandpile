package main

import("fmt"
	   "runtime"
		"os"
		//"path/filepath"
		"strconv"
		"gifhelper"
		"math/rand"
		"time")

// Run the program
func main() {

	// parse os.Args here
	if len(os.Args) != 5 {
		panic("Error: incorrect number of command line arguments.")
	}

	boardWidth, err1 := strconv.Atoi(os.Args[1])
	Check(err1)

	numCoins, err2 := strconv.Atoi(os.Args[2])
	Check(err2)

	placement := os.Args[3]

	cellWidth, err4 := strconv.Atoi(os.Args[4])
	Check(err4)
	fmt.Println(cellWidth)

	// Generate initial board
	board := InitializeBoard(boardWidth, boardWidth)

	switch placement {
	case "central":
		i := boardWidth / 2
		j := boardWidth / 2
		board[i][j] = numCoins

	case "random":
		rand.Seed(time.Now().UnixNano())
		for k := 0; k < numCoins; k++ {
			i := rand.Intn(boardWidth)
			j := rand.Intn(boardWidth)
			board[i][j]++
		}
	}

	fmt.Println("Board generated with placement:", placement)


	numProcs := runtime.NumCPU()

	// simulate serially first and time
	start1 := time.Now()
	 SimulateSandpiles(board)
	elapsed1 := time.Since(start1)
	fmt.Printf("Running serially took %s",elapsed1)
	fmt.Println()

	// then, simulate parallel and time
	start2 := time.Now()
	SimulateSandpilesParallel(board, numProcs)
	elapsed2 := time.Since(start2)
	fmt.Printf("Running parallel took %s",elapsed2)
	fmt.Println()


	// Create gif.
	timePoints := SimulateSandpilesParallel(board, numProcs)
	images := AnimateBoardsParallel(timePoints, cellWidth, numProcs)
	output := "SandPiles"
	gifhelper.ImagesToGIF(images, output)

}

func Check(err error) {
	if err != nil {
		panic(err)
	}
}