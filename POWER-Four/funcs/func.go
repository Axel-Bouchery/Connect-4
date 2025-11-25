package funcs

import (
	"html/template"
	"net/http"
	"strconv"
)

const (
	ROWS = 6
	COLS = 7
)

type Game struct {
	Board         [ROWS][COLS]string
	CurrentPlayer string
	GameOver      bool
	Winner        string
	Message       string
}

// Allow to keep the current game in memory even after multiple HTTP requests
var currentGame *Game

func init() {
	currentGame = NewGame()
}

func NewGame() *Game {
	return &Game{
		Board:         [ROWS][COLS]string{},
		CurrentPlayer: "red",
		GameOver:      false,
		Winner:        "",
		Message:       "",
	}
}

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.ParseFiles("templates/home.html"))
	tmpl.Execute(w, nil)
}

func GameHandler(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.ParseFiles("templates/game.html", "templates/board.html"))
	tmpl.Execute(w, currentGame)
}

func BoardHandler(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.ParseFiles("templates/board.html"))
	tmpl.ExecuteTemplate(w, "board", currentGame)
}

func ResetHandler(w http.ResponseWriter, r *http.Request) {
	currentGame = NewGame()
	http.Redirect(w, r, "/game", http.StatusSeeOther)
}

func CheckWin(row, col int) bool {
	player := currentGame.Board[row][col]
	directions := [][2][2]int{
		{{0, 1}, {0, -1}},
		{{1, 0}, {-1, 0}},
		{{1, 1}, {-1, -1}},
		{{1, -1}, {-1, 1}},
	}
	for _, dir := range directions {
		count := 1
		for _, d := range dir {
			r, c := row+d[0], col+d[1]
			for r >= 0 && r < ROWS && c >= 0 && c < COLS && currentGame.Board[r][c] == player {
				count++
				r += d[0]
				c += d[1]
			}
		}
		if count >= 4 {
			return true
		}
	}
	return false
}

func CheckDraw() bool {
	for col := 0; col < COLS; col++ {
		if currentGame.Board[0][col] == "" {
			return false
		}
	}
	return true
}

func PlayHandler(w http.ResponseWriter, r *http.Request) {
	if currentGame.GameOver {
		http.Redirect(w, r, "/game", http.StatusSeeOther)
		return
	}

	colStr := r.URL.Query().Get("col")
	col, err := strconv.Atoi(colStr)
	if err != nil || col < 0 || col >= COLS {
		http.Redirect(w, r, "/game", http.StatusSeeOther)
		return
	}

	// Find the lowest empty row in the selected column
	for row := ROWS - 1; row >= 0; row-- {
		if currentGame.Board[row][col] == "" {
			currentGame.Board[row][col] = currentGame.CurrentPlayer

			// Checkwin condition
			if CheckWin(row, col) {
				currentGame.GameOver = true
				if currentGame.CurrentPlayer == "red" {
					currentGame.Winner = "Red"
				} else {
					currentGame.Winner = "Yellow"
				}
				currentGame.Message = "Player " + currentGame.Winner + " has won !"

			} else if CheckDraw() {
				currentGame.GameOver = true
				currentGame.Message = "Draw !"
			} else {
				// Switch player
				if currentGame.CurrentPlayer == "red" {
					currentGame.CurrentPlayer = "yellow"
				} else {
					currentGame.CurrentPlayer = "red"
				}
			}
			break
		}
	}

	http.Redirect(w, r, "/game", http.StatusSeeOther)
}
