package main

import ("sync")
// SimulateSandpilesParallel takes as input a Board object and the number of processors.
// It returns a slice of Board objects, corresponding to repeated topples of the input
// board until we reach stability.
func SimulateSandpilesParallel(currentBoard Board, numProcs int) []Board {

	finalBoards := make([]Board,0)
	finalBoards = append(finalBoards,currentBoard)
	
	for currentBoard.CheckStablized() != 0 {
		newBoard := currentBoard.UpdateBoardParallel(numProcs)
		finalBoards = append(finalBoards,newBoard)	
		currentBoard = newBoard
	}
		

	return finalBoards
}

func (b Board) UpdateBoardParallel(numProcs int) Board {
	numRows := len(b)
	numCols := len(b[0])
	chunkSize := (numRows + numProcs - 1) / numProcs

	newBoard := InitializeBoard(numRows, numCols)

	var wg sync.WaitGroup
	for p := 0; p < numProcs; p++ {
		begin := p * chunkSize
		end := (p + 1) * chunkSize
		if end > numRows {
			end = numRows
		}

		wg.Add(1) // add 1 to wait group when go routine starts
		go func(begin, end int) {
			defer wg.Done() // when it finished, -1
			for i := begin; i < end; i++ {
				for j := 0; j < numCols; j++ {
					b.Topple(newBoard, i, j)
				}
			}
		}(begin, end)
	}

	wg.Wait() // wait until all finished.
	return newBoard
}


func InitializeBoard(numRows, numCols int) Board {
	b := make(Board, numRows)
	for i := range b {
		b[i] = make([]int, numCols)
	}

	return b
}