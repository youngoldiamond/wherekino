package handle

import (
	"errors"
	"log"
	"time"

	"github.com/youngoldiamond/wherekino/internal/base"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/youngoldiamond/wherekino/internal/schedule"
	"github.com/youngoldiamond/wherekino/internal/schedule/afisha"
)

var users map[int64]base.User

var favMovies []string = []string{
	"Горец",
	"Плетёный муж",
	"Битва моторов",
	"Лето в Бадене",
}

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
			result = append(result, session.StartTime.Format("15:04")+" "+session.Title+" "+cinema.Name())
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

	if users == nil {
		users = make(map[int64]base.User)
	}

	user, exists := users[message.Chat.ID]

	if !exists {
		user = base.User{
			Username: message.From.UserName,
			FavoriteMovies: []string{
				"Горец",
				"Плетёный муж",
				"Битва моторов",
				"Лето в Бадене",
			},
		}
	}

	defer func() { users[message.Chat.ID] = user }()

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
		case "search":
			searchResults, err := Search([]afisha.Afisha{afisha.DomKino, afisha.Rodina}, user.FavoriteMovies)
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
			for _, movie := range user.FavoriteMovies {
				msg.Text += movie + "\n"
			}
			return msg
		case "add":
			msg.Text = "Напиши название фильма, который хочешь добавить"
			user.State = base.WaitingForNewFavoriteMovie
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

		msg.Text += cinema.Name() + "\n\n"

		for _, seance := range sched {
			msg.Text += seance.StartTime.Format("15:04") + " " + seance.Title + "\n"
		}

		return msg
	}

	if user.State == base.WaitingForNewFavoriteMovie {
		user.FavoriteMovies = append(user.FavoriteMovies, message.Text)
		user.State = base.StateNull

		msg.Text = "Спасибо, уже добавил фильм в список, можешь проверить /favorites или поискать сеансы /search"
		return msg
	}

	msg.Text = "Че?"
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
