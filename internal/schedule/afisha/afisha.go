package afisha

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/youngoldiamond/wherekino/internal/schedule"
)

type body struct {
	Schedule  aSchedule `json:"Schedule"`
	PlaceInfo placeInfo `json:"PlaceInfo"`
}

type aSchedule struct {
	MovieWidget movieWidget `json:"MovieWidget"`
}

type movieWidget struct {
	Items []item `json:"Items"`
	Pager pager  `json:"Pager"`
}

type item struct {
	Movie    movie     `json:"Movie"`
	Sessions []session `json:"Sessions"`
}

type movie struct {
	Name string `json:"Name"`
}

type session struct {
	DateTime string `json:"DateTime"`
}

type pager struct {
	ItemCount int `json:"ItemCount"`
}

type placeInfo struct {
	Name string `json:"Name"`
}

var DomKino = Afisha{url: "/spb/cinema/dom-kino-3052/", name: "Дом Кино"}
var Rodina = Afisha{url: "/spb/cinema/rodina-2950/", name: "Родина"}

type Afisha struct {
	url  string
	name string
}

func New(url string) *Afisha {
	return &Afisha{url: url}
}

func (a *Afisha) Name() string {
	return a.name
}

func (a *Afisha) ID() string {
	return a.url
}

const apiUrl string = "https://www.afisha.ru%smovie/?date=%s--%s&page=%d&pageSize=32"

func (a *Afisha) Sessions(date time.Time) ([]schedule.Seance, error) {
	client := new(http.Client)

	for page := 1; ; page++ {

		request, err := http.NewRequest("GET", fmt.Sprintf(apiUrl, a.url, date.Format("2006-01-02"), date.Format("2006-01-02"), page), nil)
		if err != nil {
			return nil, err
		}

		request.Header.Add("accept", "application/json")

		resp, err := client.Do(request)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()

		log.Println(resp.Status)

		data := make([]byte, 0, 100)

		scanner := bufio.NewScanner(resp.Body)
		scanner.Buffer(make([]byte, 64*1024), 10*1024*1024)
		for scanner.Scan() {
			data = append(data, scanner.Bytes()...)
		}

		if scanner.Err() != nil {
			return nil, scanner.Err()
		}

		response := new(body)
		if err := json.Unmarshal(data, response); err != nil {
			return nil, err
		}

		a.name = response.PlaceInfo.Name
		seances := make([]schedule.Seance, 0, len(response.Schedule.MovieWidget.Items)*2)
		for _, it := range response.Schedule.MovieWidget.Items {
			for _, s := range it.Sessions {
				start, err := time.Parse(time.RFC3339, s.DateTime+"+03:00")
				if err != nil {
					return nil, err
				}
				seances = append(seances, schedule.Seance{StartTime: start, Title: it.Movie.Name})
			}
		}

		if response.Schedule.MovieWidget.Pager.ItemCount <= page*32 {
			return seances, nil
		}
	}
}

func (a *Afisha) SessionsFiltredByMovies(date time.Time, movies []string) ([]schedule.Seance, error) {
	client := new(http.Client)

	for page := 1; ; page++ {

		request, err := http.NewRequest("GET", fmt.Sprintf(apiUrl, a.url, date.Format("2006-01-02"), date.Format("2006-01-02"), page), nil)
		if err != nil {
			return nil, err
		}

		request.Header.Add("accept", "application/json")

		resp, err := client.Do(request)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()

		log.Println(resp.Status)

		data := make([]byte, 0, 100)

		scanner := bufio.NewScanner(resp.Body)
		scanner.Buffer(make([]byte, 64*1024), 10*1024*1024)
		for scanner.Scan() {
			data = append(data, scanner.Bytes()...)
		}

		if scanner.Err() != nil {
			return nil, scanner.Err()
		}

		response := new(body)
		if err := json.Unmarshal(data, response); err != nil {
			return nil, err
		}

		a.name = response.PlaceInfo.Name
		seances := make([]schedule.Seance, 0, len(movies)*2)
		for _, it := range response.Schedule.MovieWidget.Items {
			for _, movie := range movies {
				if movie == it.Movie.Name {
					for _, s := range it.Sessions {
						start, err := time.Parse(time.RFC3339, s.DateTime+"+03:00")
						if err != nil {
							return nil, err
						}
						seances = append(seances, schedule.Seance{StartTime: start, Title: it.Movie.Name})
					}
					break
				}
			}
		}

		if response.Schedule.MovieWidget.Pager.ItemCount <= page*32 {
			return seances, nil
		}
	}
}

type cinemaBody struct {
	PlaceListWidget placeListWidget `json:"PlaceListWidget"`
}

type placeListWidget struct {
	Items []cinemaItem `json:"Items"`
}

type cinemaItem struct {
	Name string `json:"Name"`
	Url  string `json:"Url"`
}

const cinemaUrl string = "https://www.afisha.ru/spb/cinema/cinema_list/page%d"

func CinemaList() ([]Afisha, error) {
	client := new(http.Client)

	cinemaItems := make([]cinemaItem, 0, 72)
	for i := range 3 {
		request, err := http.NewRequest("GET", fmt.Sprintf(cinemaUrl, i+1), nil)
		if err != nil {
			return nil, err
		}

		request.Header.Add("accept", "application/json")

		resp, err := client.Do(request)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()

		log.Println(resp.Status)

		data := make([]byte, 0, 100)

		scanner := bufio.NewScanner(resp.Body)
		scanner.Buffer(make([]byte, 64*1024), 10*1024*1024)
		for scanner.Scan() {
			data = append(data, scanner.Bytes()...)
		}

		if scanner.Err() != nil {
			return nil, scanner.Err()
		}

		response := new(cinemaBody)
		if err := json.Unmarshal(data, response); err != nil {
			return nil, err
		}

		cinemaItems = append(cinemaItems, response.PlaceListWidget.Items...)
	}

	cinemas := make([]Afisha, len(cinemaItems))
	for i := range cinemaItems {
		cinemas[i] = Afisha{url: cinemaItems[i].Url, name: cinemaItems[i].Name}
	}

	return cinemas, nil
}
