package storage

import (
	"database/sql"

	_ "github.com/lib/pq"
)

type Storage struct {
	db *sql.DB
}

func New() (Storage, error) {
	s := Storage{db: new(sql.DB)}

	var err error
	connStr := "user=wherekino password=testpassword dbname=wherekino port=8000 sslmode=disable"
	s.db, err = sql.Open("postgres", connStr)
	if err != nil {
		return s, err
	}

	if pingErr := s.db.Ping(); pingErr != nil {
		return s, pingErr
	}

	return s, nil
}

func (s *Storage) Close() {
	s.db.Close()
}

func (s *Storage) FavoriteMovies(id int64) ([]string, error) {
	query := "SELECT movie_title FROM favorite_movies WHERE user_id = $1"
	rows, err := s.db.Query(query, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	movies := make([]string, 0)
	for rows.Next() {
		var movie string

		if err := rows.Scan(&movie); err != nil {
			return nil, err
		}
		movies = append(movies, movie)
	}

	return movies, nil
}

func (s *Storage) AddFavoriteMovies(userId int64, movies ...string) error {
	query := "INSERT INTO favorite_movies (movie_title, user_id) VALUES ($1, $2)"

	for _, movie := range movies {
		result, err := s.db.Exec(query, movie, userId)
		if err != nil {
			return err
		}

		if _, err := result.RowsAffected(); err != nil {
			return err
		}
	}

	return nil
}
