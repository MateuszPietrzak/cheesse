package engine

type PieceType int

const (
	Pawn PieceType = iota
	Rook
	Knight
	Bishop
	King
	Queen
)

type Color bool

const (
	White Color = false
	Black Color = true
)

type Piece struct {
	PieceType PieceType
	Color     Color
	X         int
	Y         int
}

type Board struct {
	Pieces []Piece
}

func makePiece(pieceType PieceType, color Color, x int, y int) Piece {
	var piece Piece

	piece.PieceType = pieceType
	piece.Color = color
	piece.X = x
	piece.Y = y

	return piece
}

func EmptyBoard() Board {
	var board Board

	board.Pieces = []Piece{
		makePiece(Rook, White, 0, 0),
		makePiece(Knight, White, 1, 0),
		makePiece(Bishop, White, 2, 0),
		makePiece(Queen, White, 3, 0),
		makePiece(King, White, 4, 0),
		makePiece(Bishop, White, 5, 0),
		makePiece(Knight, White, 6, 0),
		makePiece(Rook, White, 7, 0),
		makePiece(Pawn, White, 0, 1),
		makePiece(Pawn, White, 1, 1),
		makePiece(Pawn, White, 2, 1),
		makePiece(Pawn, White, 3, 1),
		makePiece(Pawn, White, 4, 1),
		makePiece(Pawn, White, 5, 1),
		makePiece(Pawn, White, 6, 1),
		makePiece(Pawn, White, 7, 1),
		makePiece(Pawn, Black, 0, 6),
		makePiece(Pawn, Black, 1, 6),
		makePiece(Pawn, Black, 2, 6),
		makePiece(Pawn, Black, 3, 6),
		makePiece(Pawn, Black, 4, 6),
		makePiece(Pawn, Black, 5, 6),
		makePiece(Pawn, Black, 6, 6),
		makePiece(Pawn, Black, 7, 6),
		makePiece(Rook, Black, 0, 7),
		makePiece(Knight, Black, 1, 7),
		makePiece(Bishop, Black, 2, 7),
		makePiece(Queen, Black, 3, 7),
		makePiece(King, Black, 4, 7),
		makePiece(Bishop, Black, 5, 7),
		makePiece(Knight, Black, 6, 7),
		makePiece(Rook, Black, 7, 7),
	}

	return board
}

func PieceFile(p Piece) string {
	var piece string
	switch p.PieceType {
	case Pawn:
		piece = "P"
	case Rook:
		piece = "R"
	case Knight:
		piece = "N"
	case Bishop:
		piece = "B"
	case Queen:
		piece = "Q"
	case King:
		piece = "K"
	}

	var color string
	switch p.Color {
	case White:
		color = "w"
	case Black:
		color = "b"
	}

	return color + piece + ".svg"
}

func CoordinateString(x int, y int) string {
	file := string(rune('a' + x))
	rank := string(rune('1' + y))

	return file + rank
}
