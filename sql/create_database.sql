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
	"game"	INTEGER NOT NULL,
	"move"	INTEGER NOT NULL,
	"piece"	INTEGER NOT NULL,
	"destination"	INTEGER NOT NULL,
	PRIMARY KEY("game"),
	FOREIGN KEY("game") REFERENCES "game"("id") ON DELETE CASCADE
);