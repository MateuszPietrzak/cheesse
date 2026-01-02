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