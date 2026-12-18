package handle

import (
	"errors"
	"log"
	"strings"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/youngoldiamond/wherekino/internal/schedule"
	"github.com/youngoldiamond/wherekino/internal/schedule/afisha"
	"github.com/youngoldiamond/wherekino/internal/storage"
	"github.com/youngoldiamond/wherekino/internal/users"
)

var knownUsers map[int64]*users.User

var repository *storage.Storage

type Sessioner interface {
	Sessions(date time.Time) ([]schedule.Seance, error)
	Name() string
}

func Search(cinemas []afisha.Afisha, movies []string) ([]string, error) {
	result := make([]string, 0, 8)

	for _, cinema := range cinemas {
		sessions, err := cinema.SessionsFiltredByMovies(time.Now().Add(time.Hour*10), movies)
		if err != nil {
			return nil, err
		}

		for _, session := range sessions {
			result = append(result, session.StartTime.Format("15:04")+" | "+session.Title+"\t | "+cinema.Name())
		}
	}

	if len(result) == 0 {
		return nil, errors.New("Not found")
	}

	return result, nil
}

func Message(message *tgbotapi.Message) tgbotapi.MessageConfig {
	log.Printf("Handling \"%s\" message", message.Text)

	msg := tgbotapi.NewMessage(message.Chat.ID, "")

	var cinema Sessioner

	if repository == nil {
		var err error
		repository = new(storage.Storage)
		*repository, err = storage.New()
		if err != nil {
			log.Fatal(err)
		}
	}

	if knownUsers == nil {
		knownUsers = make(map[int64]*users.User)
	}

	user, exist := knownUsers[message.Chat.ID]

	if !exist {
		log.Println("new user")
		user = new(users.User)

		favMovies, err := repository.FavoriteMovies(message.Chat.ID)
		if err != nil {
			log.Println(err.Error())
			return msg
		}

		if len(favMovies) == 0 {
			err := repository.AddFavoriteMovies(message.Chat.ID,
				"Горец",
				"Плетёный муж",
				"Битва моторов",
				"Лето в Бадене",
			)

			if err != nil {
				log.Println(err.Error())
				return msg
			}
		}
	}

	defer func() { knownUsers[message.Chat.ID] = user }()

	if message.IsCommand() {
		switch message.Command() {
		case "start":
			msg.Text = "Хаай! Пока я могу:\n Посмотреть расаписание Дома Кино /domkino, Авроры /avrora и Родины /rodina на сегодня\nА ещё выдать список кинотеатров СПб /list\nВыдать список ваших любимых фильмов /favorites\nДобавить любимый фильм /add\n Поиск сеансов любимых фильмов в любимых кинотеатрах (Родина, Дом Кино, Аврора) /search"
			return msg
		case "list":
			cinemas, err := afisha.CinemaList()
			if err != nil {
				msg.Text = "Произошла чудовищная ошибка, попробуйте позже"
				log.Println(err.Error())
				return msg
			}

			var keyboard [][]tgbotapi.InlineKeyboardButton
			for _, cin := range cinemas {
				keyboard = append(keyboard, tgbotapi.NewInlineKeyboardRow(tgbotapi.NewInlineKeyboardButtonData(cin.Name(), cin.ID())))
			}
			msg.ReplyMarkup = tgbotapi.InlineKeyboardMarkup{InlineKeyboard: keyboard}
			msg.Text = "Вот список кинотеатров"
			return msg
		case "avrora":
			cinema = &schedule.Avrora{}
		case "domkino":
			cinema = &afisha.DomKino
		case "rodina":
			cinema = &afisha.Rodina
		case "search_favorite":
			favMovies, err := repository.FavoriteMovies(message.Chat.ID)
			if err != nil {
				log.Println(err.Error())
				return msg
			}

			searchResults, err := Search([]afisha.Afisha{afisha.DomKino, afisha.Rodina}, favMovies)
			if err != nil {
				msg.Text = "Ничего не нашёл, а может словил ошибку"
				log.Println(err.Error())
				return msg
			}

			for _, seance := range searchResults {
				msg.Text += seance + "\n"
			}

			return msg
		case "favorites":
			msg.Text = "Ваши любимые фильмы:\n"

			favMovies, err := repository.FavoriteMovies(message.Chat.ID)
			if err != nil {
				log.Println(err.Error())
				return msg
			}

			for _, movie := range favMovies {
				msg.Text += movie + "\n"
			}
			return msg
		case "add":
			msg.Text = "Напиши название фильма, который хочешь добавить"
			user.State = users.WaitingForNewFavoriteMovie
			return msg
		case "search":
			msg.Text = "Напиши один или несколько фильмов, разделяя их ';' и я поищу их сеансы"
			user.State = users.WaitingForMoviesToSearch
			return msg
		default:
			cinema = afisha.New(message.Command())
		}

		sched, err := cinema.Sessions(time.Now())
		if err != nil {
			msg.Text = "Произошла чудовищная ошибка, попробуйте позже"
			log.Println(err.Error())
			return msg
		}

		msg.Text += cinema.Name() + "- - - - - - - - - - - - - - - - - - -\n"

		for _, seance := range sched {
			msg.Text += seance.StartTime.Format("15:04") + " | " + seance.Title + "\n"
		}

		return msg
	}

	switch user.State {
	case users.WaitingForNewFavoriteMovie:
		user.State = users.StateNull

		if err := repository.AddFavoriteMovies(message.Chat.ID, message.Text); err != nil {
			log.Println(err.Error())
			return msg
		}

		msg.Text = "Спасибо, уже добавил фильм в список, можешь проверить /favorites или поискать сеансы /search"
		return msg
	case users.WaitingForMoviesToSearch:
		user.State = users.StateNull

		movies := strings.Split(message.Text, ";")
		for i := range movies {
			movies[i] = strings.TrimSpace(movies[i])
		}

		searchResults, err := Search([]afisha.Afisha{afisha.DomKino, afisha.Rodina}, movies)
		if err != nil {
			msg.Text = "Ничего не нашёл, а может словил ошибку"
			log.Println(err.Error())
			return msg
		}

		for _, seance := range searchResults {
			msg.Text += seance + "\n"
		}
		return msg
	default:
		msg.Text = "Че?"
	}

	return msg
}

func CallbackQuery(callbackQuery *tgbotapi.CallbackQuery) tgbotapi.MessageConfig {
	msg := tgbotapi.NewMessage(callbackQuery.Message.Chat.ID, "")

	cinema := afisha.New(callbackQuery.Data)

	sched, err := cinema.Sessions(time.Now().Add(3 * time.Hour))
	if err != nil {
		msg.Text = "Произошла чудовищная ошибка, попробуйте позже"
		log.Println(err.Error())
		return msg
	}

	msg.Text += cinema.Name() + "\n\n"

	for _, seance := range sched {
		msg.Text += seance.StartTime.Format("15:04") + " " + seance.Title + "\n"
	}

	return msg
}
