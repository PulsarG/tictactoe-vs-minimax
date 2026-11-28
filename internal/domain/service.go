package domain

func EvaluateGameStatus(g Game) string {
	winner := checkWinner(g.Board)
	if winner == 1 {
		return "win: " + g.Player1ID
	}
	if winner == 2 {
		return "win: " + g.Player2ID
	}
	if isBoardFull(g.Board) {
		return StatusDraw
	}
	if g.Status == "turn: "+g.Player1ID {
		return "turn: " + g.Player2ID
	}
	return "turn: " + g.Player1ID
}

func IsValidPlayerMove(oldBoard, newBoard []int, playerMark int) bool {
	if len(oldBoard) != 9 || len(newBoard) != 9 {
		return false
	}
	newMovesCount := 0
	for i := range 9 {
		if oldBoard[i] == newBoard[i] {
			continue
		}
		if oldBoard[i] == 0 && newBoard[i] == playerMark {
			newMovesCount++
		} else {
			return false
		}
	}
	return newMovesCount == 1
}

func MakeServerMove(board []int) {
	bestScore := -1000
	bestMove := -1

	for i := range 9 {
		if board[i] == 0 {
			board[i] = 2
			score := minimax(board, 0, false)
			board[i] = 0

			if score > bestScore {
				bestScore = score
				bestMove = i
			}
		}
	}

	if bestMove != -1 {
		board[bestMove] = 2
	}
}

func minimax(board []int, depth int, isMaximizing bool) int {
	winner := checkWinner(board)
	if winner == 2 {
		return 10 - depth
	}
	if winner == 1 {
		return depth - 10
	}
	if isBoardFull(board) {
		return 0
	}

	if isMaximizing {
		bestScore := -1000
		for i := range 9 {
			if board[i] == 0 {
				board[i] = 2
				score := minimax(board, depth+1, false)
				board[i] = 0
				if score > bestScore {
					bestScore = score
				}
			}
		}
		return bestScore
	} else {
		bestScore := 1000
		for i := 0; i < 9; i++ {
			if board[i] == 0 {
				board[i] = 1
				score := minimax(board, depth+1, true)
				board[i] = 0
				if score < bestScore {
					bestScore = score
				}
			}
		}
		return bestScore
	}
}

func checkWinner(b []int) int {
	lines := [][]int{
		{0, 1, 2}, {3, 4, 5}, {6, 7, 8},
		{0, 3, 6}, {1, 4, 7}, {2, 5, 8},
		{0, 4, 8}, {2, 4, 6},
	}

	for _, line := range lines {
		if b[line[0]] != 0 && b[line[0]] == b[line[1]] && b[line[0]] == b[line[2]] {
			return b[line[0]]
		}
	}
	return 0
}

func isBoardFull(b []int) bool {
	for _, cell := range b {
		if cell == 0 {
			return false
		}
	}
	return true
}
