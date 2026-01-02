package main

import (
	"database/sql"
	"fmt"
	"net"
	"net/http"
	"os"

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

func (a *App) home(w http.ResponseWriter, req *http.Request) {
	var token string
	if c, err := req.Cookie("auth"); err == nil {
		token = c.Value
	}

	var page templ.Component

	if len(token) == 0 {
		page = pages.HomeLoggedOut()
	} else {
		claims, _ := a.getClaims(token)

		page = pages.HomeLoggedIn(claims["name"].(string))
	}

	fmt.Println(token)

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
			"white_player"	TEXT NOT NULL,
			"black_player"	TEXT NOT NULL,
			PRIMARY KEY("id")
		);
		CREATE TABLE IF NOT EXISTS "move" (
			"game"	INTEGER NOT NULL,
			"move"	INTEGER NOT NULL,
			"piece"	INTEGER NOT NULL,
			"destination"	INTEGER NOT NULL,
			PRIMARY KEY("game"),
			FOREIGN KEY("game") REFERENCES "game"("white_player")
		);
	`)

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
