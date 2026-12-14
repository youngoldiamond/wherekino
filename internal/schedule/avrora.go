package schedule

import (
	"bufio"
	"encoding/json"
	"log"
	"net/http"
	"time"
)

const avroraApiUrl string = "https://kinokassa.kinoplan24.ru/api/v2/release/playbill/flatten?city_id=2&date="

type responsBody struct {
	Releases []release `json:"releases"`
	Seances  []seance  `json:"seances"`
}

type release struct {
	Title string `json:"title"`
	ID    int64  `json:"id"`
}

type seance struct {
	RealeaseID int64  `json:"release_id"`
	StartTime  string `json:"start_date_time"`
}

type Avrora struct{}

func (a *Avrora) Name() string {
	return "Аврора"
}

func (a *Avrora) Sessions(date time.Time) ([]Seance, error) {
	client := new(http.Client)

	request, err := http.NewRequest("GET", avroraApiUrl+date.Format("2006-01-02"), nil)
	if err != nil {
		return nil, err
	}

	request.Header.Add("X-Platform", "widget")
	request.Header.Add("X-Application-Token", "Q4uVHhNkaQiQ1SvI098z5KEtwHT5AQII")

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

	response := new(responsBody)
	if err := json.Unmarshal(data, response); err != nil {
		return nil, err
	}

	seances := make([]Seance, len(response.Seances))
	for i, s := range response.Seances {
		for _, r := range response.Releases {
			if r.ID == s.RealeaseID {
				start, err := time.Parse(time.RFC3339, s.StartTime)
				if err != nil {
					return nil, err
				}
				seances[i] = Seance{StartTime: start, Title: r.Title}
			}
		}
	}
	return seances, nil
}
