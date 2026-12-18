package users

type UserState int

const (
	StateNull = iota
	WaitingForNewFavoriteMovie
)

type User struct {
	State UserState
}
