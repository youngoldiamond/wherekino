package base

type UserState int

const (
	StateNull = iota
	WaitingForNewFavoriteMovie
)

type User struct {
	Username       string
	State          UserState
	FavoriteMovies []string
}
