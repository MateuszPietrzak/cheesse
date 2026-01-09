package main

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"strconv"
	"time"

	database "github.com/MateuszPietrzak/cheesse/db"
	"github.com/MateuszPietrzak/cheesse/engine"
	"github.com/MateuszPietrzak/cheesse/templates/pages"
	"github.com/a-h/templ"
	"github.com/golang-jwt/jwt/v5"
	_ "github.com/golang-jwt/jwt/v5"
	"github.com/joho/godotenv"
	_ "github.com/mattn/go-sqlite3"
)

type App struct {
	DB        *sql.DB
	JwtSecret string
}

type Claims struct {
	Id   int64
	Name string
}

var dev = true

func disableCacheInDevMode(next http.Handler) http.Handler {
	if !dev {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

func (a *App) getClaims(tokenString string) (Claims, error) {
	var claimsStruct Claims

	token, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
		return []byte(a.JwtSecret), nil
	})
	if err != nil || !token.Valid {
		return claimsStruct, err
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return claimsStruct, err
	}

	playerIdStr := claims["id"].(string)
	playerName := claims["name"].(string)

	playerId, err := strconv.ParseInt(playerIdStr, 10, 64)
	if err != nil {
		return claimsStruct, err
	}

	claimsStruct.Id = playerId
	claimsStruct.Name = playerName

	return claimsStruct, nil
}

func (a *App) register(w http.ResponseWriter, req *http.Request) {
	if err := req.ParseForm(); err != nil {
		http.Error(w, "bad request", 400)
		return
	}

	name := req.FormValue("name")

	playerId, err := database.InsertPlayer(a.DB, name)
	if err != nil {
		log.Fatal(err)
	}

	claims := jwt.MapClaims{
		"id":   strconv.Itoa(int(playerId)),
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

func (a *App) logIn(w http.ResponseWriter, req *http.Request) {
	if err := req.ParseForm(); err != nil {
		http.Error(w, "bad request", 400)
		return
	}

	playerId, err := strconv.ParseInt(req.FormValue("id"), 10, 64)
	if err != nil {
		http.Redirect(w, req, "/", http.StatusSeeOther)
		return
	}
	code := req.FormValue("code")

	player, err := database.SelectPlayer(a.DB, playerId)
	if err == sql.ErrNoRows {
		http.Redirect(w, req, "/", http.StatusSeeOther)
		return
	} else if err != nil {
		http.Redirect(w, req, "/", http.StatusSeeOther)
		return
	}

	valid, err := database.ValidateRecoveryCode(a.DB, playerId, code)
	if err != nil {
		http.Redirect(w, req, "/", http.StatusSeeOther)
		return
	}

	if !valid {
		http.Redirect(w, req, "/", http.StatusSeeOther)
		return
	}

	claims := jwt.MapClaims{
		"id":   strconv.Itoa(int(playerId)),
		"name": player.Name,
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

	claims, err := a.getClaims(token)
	if err != nil {
		log.Fatal(err)
	}
	playerId := claims.Id

	_, err = database.InsertGameRequest(a.DB, playerId)
	if err != nil {
		log.Fatal(err)
	}

	http.Redirect(w, req, "/", http.StatusSeeOther)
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
	playerId := claims.Id

	gameId, err := strconv.ParseInt(req.FormValue("id"), 10, 64)
	if err != nil {
		http.Redirect(w, req, "/", http.StatusSeeOther)
		return
	}

	gameRequest, err := database.SelectGameRequest(a.DB, gameId)
	if err != nil {
		log.Fatal(err)
		return
	}

	if gameRequest.PlayerId == playerId {
		http.Redirect(w, req, "/", http.StatusSeeOther)
		return
	}

	err = database.InsertGame(a.DB, gameId, playerId, gameRequest.PlayerId)
	if err != nil {
		log.Fatal(err)
	}

	gamePath := fmt.Sprintf("/game/%d", gameId)
	http.Redirect(w, req, gamePath, http.StatusSeeOther)
}

func (a *App) move(w http.ResponseWriter, req *http.Request) {
	if err := req.ParseForm(); err != nil {
		http.Error(w, "bad request", 400)
		return
	}

	gameId, err := strconv.ParseInt(req.FormValue("gameId"), 10, 64)
	if err != nil {
		http.Redirect(w, req, "/", http.StatusSeeOther)
		return
	}
	from := req.FormValue("from")
	to := req.FormValue("to")

	game, err := database.SelectGame(a.DB, gameId)
	if err != nil {
		http.Redirect(w, req, "/", http.StatusSeeOther)
		return
	}

	var token string
	if c, err := req.Cookie("auth"); err == nil {
		token = c.Value
	}

	if len(token) == 0 {
		gamePath := fmt.Sprintf("/game/%d", gameId)
		http.Redirect(w, req, gamePath, http.StatusSeeOther)
		return
	}

	claims, err := a.getClaims(token)
	if err != nil {
		gamePath := fmt.Sprintf("/game/%d", gameId)
		http.Redirect(w, req, gamePath, http.StatusSeeOther)
		return
	}

	if game.MovesCount%2 == 0 && claims.Id != game.WhitePlayerId {
		gamePath := fmt.Sprintf("/game/%d", gameId)
		http.Redirect(w, req, gamePath, http.StatusSeeOther)
		return
	}

	if game.MovesCount%2 == 1 && claims.Id != game.BlackPlayerId {
		gamePath := fmt.Sprintf("/game/%d", gameId)
		http.Redirect(w, req, gamePath, http.StatusSeeOther)
		return
	}

	// TODO actual move code
	move := from + to

	err = database.InsertMove(a.DB, game, move)
	fmt.Println("Inserted a move ", move)
	if err != nil {
		gamePath := fmt.Sprintf("/game/%d", gameId)
		http.Redirect(w, req, gamePath, http.StatusSeeOther)
		return
	}

	gamePath := fmt.Sprintf("/game/%d", gameId)
	http.Redirect(w, req, gamePath, http.StatusSeeOther)
}

func (a *App) homePage(w http.ResponseWriter, req *http.Request) {
	var token string
	if c, err := req.Cookie("auth"); err == nil {
		token = c.Value
	}

	if len(token) == 0 {
		page := pages.HomeLoggedOut()

		templ.Handler(page).ServeHTTP(w, req)
		return
	}

	claims, err := a.getClaims(token)
	if err != nil {
		a.logOut(w, req)
		return
	}
	playerName := claims.Name
	playerId := claims.Id

	gameRequests, err := database.SelectGameRequests(a.DB, playerId)
	if err != nil {
		log.Fatal(err)
	}

	games, err := database.SelectGames(a.DB, playerId)
	if err != nil {
		log.Fatal(err)
	}

	page := pages.HomeLoggedIn(playerName, gameRequests, games)

	templ.Handler(page).ServeHTTP(w, req)
}

func (a *App) gamePage(w http.ResponseWriter, req *http.Request) {
	var token string
	if c, err := req.Cookie("auth"); err == nil {
		token = c.Value
	}

	if len(token) == 0 {
		http.Redirect(w, req, "/", http.StatusSeeOther)
		return
	}

	claims, err := a.getClaims(token)
	if err != nil {
		http.Redirect(w, req, "/", http.StatusSeeOther)
		return
	}

	gameId, err := strconv.ParseInt(req.PathValue("id"), 10, 64)
	if err != nil {
		http.Redirect(w, req, "/", http.StatusSeeOther)
		return
	}

	gameRequest, err := database.SelectGameRequest(a.DB, gameId)
	if err == nil {
		page := pages.GameRequest(gameRequest.Id)
		templ.Handler(page).ServeHTTP(w, req)
		return
	} else if err != sql.ErrNoRows {
		log.Fatal(err)
	}

	game, err := database.SelectGame(a.DB, gameId)
	if err == nil {
		board, err := database.SelectGameBoard(a.DB, gameId)
		if err != nil {
			log.Fatal(err)
		}

		whitePlayer, err := database.SelectPlayer(a.DB, game.WhitePlayerId)
		if err != nil {
			log.Fatal(err)
		}

		blackPlayer, err := database.SelectPlayer(a.DB, game.BlackPlayerId)
		if err != nil {
			log.Fatal(err)
		}

		page := pages.Game(claims.Id, game, whitePlayer, blackPlayer, board)
		templ.Handler(page).ServeHTTP(w, req)
		return
	} else if err != sql.ErrNoRows {
		log.Fatal(err)
	}

	page := pages.GameNotFound(gameId)
	templ.Handler(page).ServeHTTP(w, req)
}

func (a *App) selectMovePage(w http.ResponseWriter, req *http.Request) {
	var token string
	if c, err := req.Cookie("auth"); err == nil {
		token = c.Value
	}

	if len(token) == 0 {
		http.Redirect(w, req, "/", http.StatusSeeOther)
		return
	}

	claims, err := a.getClaims(token)
	if err != nil {
		http.Redirect(w, req, "/", http.StatusSeeOther)
		return
	}

	gameId, err := strconv.ParseInt(req.PathValue("id"), 10, 64)
	if err != nil {
		http.Redirect(w, req, "/", http.StatusSeeOther)
		return
	}

	game, err := database.SelectGame(a.DB, gameId)
	if err == nil {
		board, err := database.SelectGameBoard(a.DB, gameId)
		if err != nil {
			log.Fatal(err)
		}

		whitePlayer, err := database.SelectPlayer(a.DB, game.WhitePlayerId)
		if err != nil {
			log.Fatal(err)
		}

		blackPlayer, err := database.SelectPlayer(a.DB, game.BlackPlayerId)
		if err != nil {
			log.Fatal(err)
		}

		loc := req.PathValue("loc")
		piece := engine.GetPieceByLocationCode(board, loc)
		legalMoves := engine.GetLegalMoves(board, piece)

		page := pages.SelectMove(claims.Id, game, whitePlayer, blackPlayer, board, loc, legalMoves)
		templ.Handler(page).ServeHTTP(w, req)
		return
	} else if err != sql.ErrNoRows {
		log.Fatal(err)
	}

	page := pages.GameNotFound(gameId)
	templ.Handler(page).ServeHTTP(w, req)
}

func generateRecoveryCode() (key string, hash string) {
	key = rand.Text()

	hashVar := sha256.New()
	hashVar.Write([]byte(key))

	hash = string(hashVar.Sum(nil))

	return
}

func (a *App) recoveryCodesPage(w http.ResponseWriter, req *http.Request) {
	var token string
	if c, err := req.Cookie("auth"); err == nil {
		token = c.Value
	}

	if len(token) == 0 {
		http.Redirect(w, req, "/", http.StatusSeeOther)
		return
	}

	claims, err := a.getClaims(token)
	if err != nil {
		a.logOut(w, req)
		return
	}
	playerId := claims.Id

	var codes []string
	var hashes []string

	expiryDate := time.Now().Add(time.Hour * 24 * 7)

	for range 5 {
		key, hash := generateRecoveryCode()

		codes = append(codes, key)
		hashes = append(hashes, hash)
	}

	err = database.InsertRecoveryCodes(a.DB, playerId, hashes, expiryDate)
	if err != nil {
		http.Redirect(w, req, "/", http.StatusSeeOther)
		return
	}

	page := pages.RecoveryCodes(playerId, codes)
	templ.Handler(page).ServeHTTP(w, req)
}

func main() {
	godotenv.Load()
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		panic(err)
	}
	defer db.Close()

	err = database.CreateSchema(db)
	if err != nil {
		log.Fatal(err)
	}

	jwt_secret := os.Getenv("JWT_SECRET")
	fmt.Println("jwt token:", jwt_secret)

	app := &App{
		DB:        db,
		JwtSecret: jwt_secret,
	}

	fs := http.FileServer(http.Dir("./static"))

	http.Handle("GET /static/", disableCacheInDevMode(http.StripPrefix("/static/", fs)))

	http.HandleFunc("GET /", app.homePage)
	http.HandleFunc("GET /game/{id}/{loc}", app.selectMovePage)
	http.HandleFunc("GET /game/{id}", app.gamePage)
	http.HandleFunc("GET /recovery_codes", app.recoveryCodesPage)

	http.HandleFunc("POST /api/register", app.register)
	http.HandleFunc("POST /api/log_in", app.logIn)
	http.HandleFunc("POST /api/logout", app.logOut)
	http.HandleFunc("POST /api/game", app.newGame)
	http.HandleFunc("POST /api/join_game", app.joinGame)
	http.HandleFunc("POST /api/move", app.move)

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
