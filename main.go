package main

import (
	"database/sql"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"strconv"

	"github.com/MateuszPietrzak/cheesse/templates/pages"
	"github.com/a-h/templ"
	"github.com/golang-jwt/jwt/v5"
	_ "github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/joho/godotenv"
	_ "github.com/mattn/go-sqlite3"
)

type App struct {
	DB        *sql.DB
	JwtSecret string
}

func (a *App) getClaims(tokenString string) (jwt.MapClaims, error) {
	token, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
		return []byte(a.JwtSecret), nil
	})
	if err != nil || !token.Valid {
		return nil, err
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, err
	}

	return claims, nil
}

func (a *App) register(w http.ResponseWriter, req *http.Request) {
	if err := req.ParseForm(); err != nil {
		http.Error(w, "bad request", 400)
		return
	}

	id := uuid.NewString()
	name := req.FormValue("name")

	fmt.Println(id, name)

	claims := jwt.MapClaims{
		"id":   id,
		"name": name,
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	token, _ := t.SignedString([]byte(a.JwtSecret))
	http.SetCookie(w, &http.Cookie{
		Name:     "auth",
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   false,
		SameSite: http.SameSiteLaxMode,
	})

	http.Redirect(w, req, "/", http.StatusSeeOther)
}

func (a *App) logOut(w http.ResponseWriter, req *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     "auth",
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   false,
		SameSite: http.SameSiteLaxMode,
	})
	http.Redirect(w, req, "/", http.StatusSeeOther)
}

func (a *App) newGame(w http.ResponseWriter, req *http.Request) {
	var token string
	if c, err := req.Cookie("auth"); err == nil {
		token = c.Value
	}

	if len(token) == 0 {
		http.Redirect(w, req, "/", http.StatusSeeOther)
		return
	}

	claims, _ := a.getClaims(token)
	playerName := claims["name"].(string)
	playerId := claims["id"].(string)

	stmt, err := a.DB.Prepare("INSERT INTO game(white_player, white_player_name) VALUES(?, ?);")
	if err != nil {
		log.Fatal(err)
	}
	defer stmt.Close()

	res, err := stmt.Exec(playerId, playerName)
	if err != nil {
		log.Fatal(err)
	}

	gameId, err := res.LastInsertId()
	if err != nil {
		log.Fatal(err)
	}

	gamePath := fmt.Sprintf("/game/%d", gameId)

	http.Redirect(w, req, gamePath, http.StatusSeeOther)
}

func (a *App) joinGame(w http.ResponseWriter, req *http.Request) {
	if err := req.ParseForm(); err != nil {
		http.Error(w, "bad request", 400)
		return
	}

	var token string
	if c, err := req.Cookie("auth"); err == nil {
		token = c.Value
	}

	if len(token) == 0 {
		http.Redirect(w, req, "/", http.StatusSeeOther)
		return
	}

	claims, _ := a.getClaims(token)
	playerName := claims["name"].(string)
	playerId := claims["id"].(string)

	fmt.Println(playerId, playerName)

	gameId, err := strconv.Atoi(req.FormValue("id"))
	if err != nil {
		log.Fatal(err)
	}

	stmt, err := a.DB.Prepare("SELECT white_player FROM game WHERE id = ?;")
	if err != nil {
		log.Fatal(err)
	}

	rows, err := stmt.Query(gameId)
	if err != nil {
		log.Fatal(err)
	}

	if !rows.Next() {
		fmt.Println("Game not found!")
		http.Redirect(w, req, "/", http.StatusSeeOther)
		return
	}

	var otherPlayer sql.NullString
	err = rows.Scan(&otherPlayer)
	if err != nil {
		log.Fatal(err)
	}

	if !otherPlayer.Valid {
		fmt.Println("Invalid game - no other player!")
		http.Redirect(w, req, "/", http.StatusSeeOther)
		return
	}

	if otherPlayer.String == playerId {
		fmt.Println("Invalid game - cannot join own game!")
		http.Redirect(w, req, "/", http.StatusSeeOther)
		return
	}

	fmt.Println(otherPlayer.String)
	rows.Close()
	stmt.Close()

	updateStmt, err := a.DB.Prepare("UPDATE game SET black_player = ?, black_player_name = ? WHERE id = ?")
	if err != nil {
		log.Fatal(err)
	}
	defer updateStmt.Close()

	_, err = updateStmt.Exec(playerId, playerName, gameId)
	if err != nil {
		log.Fatal(err)
	}

	gamePath := fmt.Sprintf("/game/%d", gameId)
	http.Redirect(w, req, gamePath, http.StatusSeeOther)
}

func (a *App) home(w http.ResponseWriter, req *http.Request) {
	var token string
	if c, err := req.Cookie("auth"); err == nil {
		token = c.Value
	}

	if len(token) == 0 {
		page := pages.HomeLoggedOut()

		templ.Handler(page).ServeHTTP(w, req)
		return
	}
	claims, _ := a.getClaims(token)
	playerName := claims["name"].(string)
	playerId := claims["id"].(string)

	stmt, err := a.DB.Prepare("SELECT id, white_player_name, black_player_name FROM game WHERE white_player = ? OR black_player = ?;")
	if err != nil {
		log.Fatal(err)
	}
	defer stmt.Close()

	rows, err := stmt.Query(playerId, playerId)
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	var games []pages.GameOverview
	for rows.Next() {
		var g pages.GameOverview
		if err := rows.Scan(&g.Id, &g.WhitePlayerName, &g.BlackPlayerName); err != nil {
			log.Fatal(err)
		}
		games = append(games, g)
	}

	page := pages.HomeLoggedIn(playerName, games)

	templ.Handler(page).ServeHTTP(w, req)
}

func (a *App) game(w http.ResponseWriter, req *http.Request) {
	var token string
	if c, err := req.Cookie("auth"); err == nil {
		token = c.Value
	}

	if len(token) == 0 {
		http.Redirect(w, req, "/", http.StatusSeeOther)
		return
	}

	page := pages.Game(req.PathValue("id"))

	templ.Handler(page).ServeHTTP(w, req)
}

func main() {
	godotenv.Load()
	db, err := sql.Open("sqlite3", "./db.sqlite")
	if err != nil {
		panic(err)
	}
	defer db.Close()

	_, err = db.Exec(`

CREATE TABLE IF NOT EXISTS "game" (
	"id"	INTEGER NOT NULL,
	"white_player"	TEXT,
	"black_player"	TEXT,
	"white_player_name"	TEXT,
	"black_player_name"	TEXT,
	PRIMARY KEY("id" AUTOINCREMENT)
);
CREATE TABLE IF NOT EXISTS "move" (
	"game"	INTEGER NOT NULL,
	"move"	INTEGER NOT NULL,
	"piece"	INTEGER NOT NULL,
	"destination"	INTEGER NOT NULL,
	PRIMARY KEY("game"),
	FOREIGN KEY("game") REFERENCES "game"("id") ON DELETE CASCADE
);

	`)

	if err != nil {
		log.Fatal(err)
	}

	jwt_secret := os.Getenv("JWT_SECRET")
	fmt.Println("jwt token:", jwt_secret)

	app := &App{
		DB:        db,
		JwtSecret: jwt_secret,
	}

	http.HandleFunc("GET /", app.home)
	http.HandleFunc("GET /game/{id}", app.game)
	http.HandleFunc("POST /api/register", app.register)
	http.HandleFunc("POST /api/logout", app.logOut)
	http.HandleFunc("POST /api/game", app.newGame)
	http.HandleFunc("POST /api/join_game", app.joinGame)

	socketPath := os.Getenv("UNIX_SOCKET")
	useSocket := socketPath != ""
	if useSocket {
		os.Remove(socketPath)

		listener, err := net.Listen("unix", socketPath)
		if err != nil {
			panic(err)
		}
		defer listener.Close()

		os.Chmod(socketPath, 0660)

		fmt.Println("Listening on Unix socket", socketPath)
		http.Serve(listener, nil)
	} else {
		port := os.Getenv("HTTP_PORT")
		if port == "" {
			port = "8080"
		}
		fmt.Println("Listening on port", port)
		http.ListenAndServe(":"+port, nil)
	}
}
