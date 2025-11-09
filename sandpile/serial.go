package main

func SimulateSandpiles(currentBoard Board) []Board {

	finalBoards := make([]Board, 0)
	finalBoards = append(finalBoards, currentBoard)
	
	for currentBoard.CheckStablized() != 0 {
		newBoard := currentBoard.UpdateBoard()
		finalBoards = append(finalBoards, newBoard)
		currentBoard = newBoard
	}

	return finalBoards
}

func (b Board) CheckStablized() int {
	val := 0
	for i := range b {
		for j := range b[i] {
			if b[i][j] >= 4 {
				val++
			}
		}
	}
	return val
}

func (currentBoard Board) UpdateBoard() Board {
	numRows := len(currentBoard)
	numCols := len(currentBoard[0])
	newBoard := InitializeBoard(numRows, numCols)

	for i := range currentBoard {
		for j := range currentBoard[i] {
			currentBoard.Topple(newBoard, i, j)
		}
	}
	return newBoard
}

func (b Board) Topple(targetBoard Board, row, col int) {
	val := b[row][col]
	targetBoard[row][col] += val

	if val < 4 {
		return
	}

	targetBoard[row][col] -= 4

	directions := [][2]int{
		{-1, 0}, // top
		{1, 0},  // bottom
		{0, -1}, // left
		{0, 1},  // right
	}

	for _, d := range directions {
		i, j := row+d[0], col+d[1]
		if b.InField(i, j) {
			targetBoard[i][j]++
		}
	}
}

func (b Board) InField(i, j int) bool {
	if i < 0 || j < 0 {
		return false
	}
	if i >= len(b) || j >= len(b[i]) {
		return false
	}
	return true
}
