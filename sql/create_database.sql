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