package database

import (
	"crypto/sha256"
	"database/sql"
	"time"

	"github.com/MateuszPietrzak/cheesse/engine"
)

func CreateSchema(db *sql.DB) error {
	_, err := db.Exec(`
CREATE TABLE IF NOT EXISTS "player" (
	"id"	INTEGER NOT NULL,
	"name"	TEXT NOT NULL,
	PRIMARY KEY("id" AUTOINCREMENT)
);
CREATE TABLE IF NOT EXISTS "recovery_code" (
	"player_id"   INTEGER NOT NULL,
	"hash"        TEXT NOT NULL,
	"expiry_date" INTEGER NOT NULL,
	FOREIGN KEY("player_id") REFERENCES "player"("id") ON DELETE CASCADE
);
CREATE TABLE IF NOT EXISTS "game" (
	"id"	INTEGER NOT NULL,
	"white_player_id"	INTEGER NOT NULL,
	"black_player_id"	INTEGER NOT NULL,
	"moves_count" INTEGER NOT NULL,
	PRIMARY KEY("id"),
	FOREIGN KEY("black_player_id") REFERENCES "player"("id") ON DELETE CASCADE,
	FOREIGN KEY("white_player_id") REFERENCES "player"("id") ON DELETE CASCADE
);
CREATE TABLE IF NOT EXISTS "game_request" (
	"id"	INTEGER NOT NULL,
	"player_id"	INTEGER NOT NULL,
	PRIMARY KEY("id" AUTOINCREMENT),
	FOREIGN KEY("player_id") REFERENCES "player"("id") ON DELETE CASCADE
);
CREATE TABLE IF NOT EXISTS "move" (
	"game_id"	INTEGER NOT NULL,
	"move_id"	INTEGER NOT NULL,
	"move" TEXT NOT NULL,
	PRIMARY KEY("game_id", "move_id"),
	FOREIGN KEY("game_id") REFERENCES "game"("id") ON DELETE CASCADE
);
	`)

	return err
}

func InsertPlayer(db *sql.DB, name string) (int64, error) {
	stmt, err := db.Prepare("INSERT INTO player(name) VALUES (?);")
	if err != nil {
		return 0, err
	}
	defer stmt.Close()

	res, err := stmt.Exec(name)
	if err != nil {
		return 0, err
	}

	playerId, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}

	return playerId, nil
}

type Player struct {
	Id   int64
	Name string
}

func SelectPlayer(db *sql.DB, id int64) (Player, error) {
	var player Player

	stmt, err := db.Prepare("SELECT * FROM player WHERE id=?;")
	if err != nil {
		return player, err
	}
	defer stmt.Close()

	err = stmt.QueryRow(id).Scan(&player.Id, &player.Name)
	if err != nil {
		return player, err
	}

	return player, nil
}

func InsertGameRequest(db *sql.DB, playerId int64) (int64, error) {
	stmt, err := db.Prepare("INSERT INTO game_request(player_id) VALUES (?);")
	if err != nil {
		return 0, err
	}
	defer stmt.Close()

	res, err := stmt.Exec(playerId)
	if err != nil {
		return 0, err
	}

	gameId, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}

	return gameId, err
}

type GameRequest struct {
	Id       int64
	PlayerId int64
}

func SelectGameRequest(db *sql.DB, gameId int64) (GameRequest, error) {
	var gameRequest GameRequest

	stmt, err := db.Prepare("SELECT id, player_id FROM game_request WHERE id=?;")
	if err != nil {
		return gameRequest, err
	}
	defer stmt.Close()

	err = stmt.QueryRow(gameId).Scan(&gameRequest.Id, &gameRequest.PlayerId)
	if err != nil {
		return gameRequest, err
	}

	return gameRequest, nil
}

func SelectGameRequests(db *sql.DB, playerId int64) ([]GameRequest, error) {
	var gameRequests []GameRequest

	stmt, err := db.Prepare("SELECT id, player_id FROM game_request WHERE player_id=?;")
	if err != nil {
		return gameRequests, err
	}
	defer stmt.Close()

	rows, err := stmt.Query(playerId)
	for rows.Next() {
		var gameRequest GameRequest

		err = rows.Scan(&gameRequest.Id, &gameRequest.PlayerId)
		if err != nil {
			return gameRequests, err
		}

		gameRequests = append(gameRequests, gameRequest)
	}

	return gameRequests, nil
}

func InsertGame(db *sql.DB, gameId int64, whitePlayerId int64, blackPlayerId int64) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}

	stmtAdd, err := tx.Prepare("INSERT INTO game(id, white_player_id, black_player_id, moves_count) VALUES (?, ?, ?, 0);")
	if err != nil {
		return err
	}

	_, err = stmtAdd.Exec(gameId, whitePlayerId, blackPlayerId)
	if err != nil {
		return err
	}

	stmtAdd.Close()

	stmtDel, err := tx.Prepare("DELETE FROM game_request WHERE id=?;")
	if err != nil {
		return err
	}

	_, err = stmtDel.Exec(gameId)
	if err != nil {
		return err
	}

	stmtDel.Close()

	err = tx.Commit()
	if err != nil {
		return err
	}

	return nil
}

type Game struct {
	Id            int64
	WhitePlayerId int64
	BlackPlayerId int64
	MovesCount    int64
}

func SelectGame(db *sql.DB, gameId int64) (Game, error) {
	var game Game

	stmt, err := db.Prepare("SELECT * FROM game WHERE id=?;")
	if err != nil {
		return game, err
	}
	defer stmt.Close()

	err = stmt.QueryRow(gameId).Scan(&game.Id, &game.WhitePlayerId, &game.BlackPlayerId, &game.MovesCount)
	if err != nil {
		return game, err
	}

	return game, nil
}

func SelectGames(db *sql.DB, playerId int64) ([]Game, error) {
	var games []Game

	stmt, err := db.Prepare("SELECT * FROM game WHERE white_player_id=? OR black_player_id=?;")
	if err != nil {
		return games, err
	}
	defer stmt.Close()

	rows, err := stmt.Query(playerId, playerId)
	if err != nil {
		return games, err
	}

	for rows.Next() {
		var game Game

		err = rows.Scan(&game.Id, &game.WhitePlayerId, &game.BlackPlayerId, &game.MovesCount)
		if err != nil {
			return games, err
		}

		games = append(games, game)
	}

	return games, nil
}

func InsertRecoveryCodes(db *sql.DB, playerId int64, hashes []string, expiryDate time.Time) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Commit()

	stmtDel, err := tx.Prepare("DELETE FROM recovery_code WHERE player_id=?")
	if err != nil {
		return err
	}

	_, err = stmtDel.Exec(playerId)
	if err != nil {
		return err
	}
	stmtDel.Close()

	unixTimestep := expiryDate.Unix()

	for _, h := range hashes {
		stmt, err := tx.Prepare("INSERT INTO recovery_code(player_id, hash, expiry_date) VALUES (?, ?, ?);")
		if err != nil {
			return err
		}

		_, err = stmt.Exec(playerId, h, unixTimestep)
		if err != nil {
			stmt.Close()
			return err
		}

		stmt.Close()
	}

	return nil
}

func ValidateRecoveryCode(db *sql.DB, playerId int64, code string) (bool, error) {
	tx, err := db.Begin()
	if err != nil {
		return false, err
	}
	defer tx.Commit()

	hashVar := sha256.New()
	hashVar.Write([]byte(code))
	hash := string(hashVar.Sum(nil))

	stmtCheck, err := tx.Prepare("SELECT * FROM recovery_code WHERE player_id=? AND hash=?;")
	if err != nil {
		return false, err
	}

	rows, err := stmtCheck.Query(playerId, hash)
	if err != nil {
		stmtCheck.Close()
		return false, err
	}

	if !rows.Next() {
		stmtCheck.Close()
		return false, nil
	}

	stmtCheck.Close()

	stmtDelete, err := tx.Prepare("DELETE FROM recovery_code WHERE player_id=? AND hash=?;")
	if err != nil {
		return false, err
	}

	_, err = stmtDelete.Exec(playerId, hash)
	if err != nil {
		stmtDelete.Close()
		return false, err
	}

	stmtDelete.Close()

	return true, nil
}

func InsertMove(db *sql.DB, game Game, move string) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Commit()

	stmtGame, err := tx.Prepare("UPDATE game SET moves_count=? WHERE id=?;")
	if err != nil {
		return err
	}

	moveId := game.MovesCount + 1
	_, err = stmtGame.Exec(moveId, game.Id)
	if err != nil {
		stmtGame.Close()
		return err
	}

	stmtGame.Close()

	stmtMove, err := tx.Prepare("INSERT INTO move(game, move_id, move) VALUES (?, ?, ?);")
	if err != nil {
		return err
	}

	_, err = stmtMove.Exec(game.Id, moveId, move)
	if err != nil {
		stmtMove.Close()
		return err
	}

	stmtMove.Close()

	return nil
}

type Move struct {
	GameId int64
	MoveId int64
	Move   string
}

func SelectGameBoard(db *sql.DB, gameId int64) (engine.Board, error) {
	board := engine.EmptyBoard()

	stmt, err := db.Prepare("SELECT move FROM move WHERE game_id=? ORDER BY move_id ASC;")
	if err != nil {
		return board, err
	}
	defer stmt.Close()

	rows, err := stmt.Query(gameId)

	var moves []string
	for rows.Next() {
		var move string
		err = rows.Scan(&move)
		if err != nil {
			return board, err
		}
		moves = append(moves, move)
	}

	return engine.ApplyMoves(board, moves), nil
}
