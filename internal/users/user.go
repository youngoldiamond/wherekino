package users

type UserState int

const (
	StateNull = iota
	WaitingForNewFavoriteMovie
	WaitingForMoviesToSearch
)

type User struct {
	State UserState
}
