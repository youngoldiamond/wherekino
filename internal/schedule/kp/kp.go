package kp

import (
	"bufio"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/youngoldiamond/wherekino/internal/schedule"
)

const apiUrl = "https://www.kinopoisk.ru/afisha/city/2/cinema/281292/?page=1"

type body struct {
	Models models `json:"models"`
	Page   page   `json:"page"`
}

type models struct {
	BasicFilms map[string]film `json:"basicFilms"`
}

type film struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
}

type page struct {
	Schedule []event `json:"schedule"`
}

type event struct {
	FilmId  int      `json:"filmId"`
	Formats []format `json:"formats"`
}

type format struct {
	Sessions []session `json:"sessions"`
}

type session struct {
	Time string `json:"time"`
}

type captcha struct {
	Type string `json:"type"`
}

type Kp struct {
	name string
}

func (k *Kp) Sessions(date time.Time) ([]schedule.Seance, error) {
	client := new(http.Client)

	request, err := http.NewRequest("GET", apiUrl, nil)
	if err != nil {
		return nil, err
	}

	request.Header.Add("accept", "application/json")
	/*request.AddCookie(&http.Cookie{Name: "disable_server_sso_redirect", Value: "1"})
	request.AddCookie(&http.Cookie{Name: "initialUtm", Value: "{%22utm_referrer%22:%22www.kinopoisk.ru%22}"})
	request.AddCookie(&http.Cookie{Name: "finalUtm", Value: "{%22utm_referrer%22:%22www.kinopoisk.ru%22}"})*/
	request.Header.Add("Cookie", "_csrf=4jJAcaqkAiQbIrzl6o7_WtdE; pi=O2oaNlu6fGhZ82XVUNIT6f4bhxGCOzB8HMpznIDU2eHlEMSWc6zBTPd6WP9mYFMkRFyGD5DFw6fU5Af2OYga9sPLh0k=; yashr=4830324451794488793; yandex_login=; i=NsND5sWjIqFUU+tRz/iUJR+xYGduXGL1mcOdwana/b8r5DV90wr8a/XSZvbDxAtnHHGv7EO/4ljfQPClXsX1wEh3LNc=; yandexuid=165113381794488793; no-re-reg-required=1; gdpr=0; _ym_uid=179448879717664739; _ym_isad=2; mdd=0; PHPSESSID=825a6e3b1087696a0b2b2469f822a643; user-geo-region-id=2; user-geo-country-id=2; desktop_session_key=a658312e68903a80563eb2f425177311a3936ad64ab12266fc30b53e51766319d2b27c7f4d90cd1e07db34cc5e8f8af72f1e13d9ee66ee528ab6c57f80ec0733a5fef89b56b3cf1f048e53d6d77c291749b8c2478a82d2b8e64412f2df874024a94b46163fa29e48936f16bb6be25dae; desktop_session_key.sig=1roSieVSJQL9vJZKebeN4QMmXOs; mobile=no; _csrf_csrf_token=zUcECVeDRHL4UX0cDgSKqsurZuesKFx8alTB32b2M6Q; cycada=3R6qcnKilYVDejfbNS4raf46YP5r4C6XmCocBeMGvro=; disable_server_sso_redirect=1; ya_sess_id=noauth:1794495143; sessar=1.2190111.CiAxBahaSP98dURw2DIEqAZVqOjSCZUGZqOtKU94xARhQA.UV83Jypstef8wilX7uQt2Hd0UVgN0LeEONSdSXEjtIc; ys=c_chck.3911608050; mda2_beacon=1794495143596; sso_status=sso.passport.yandex.ru:synchronized; initialUtm={%22utm_referrer%22:%22www.kinopoisk.ru%22}; finalUtm={%22utm_referrer%22:%22www.kinopoisk.ru%22}; yandex_plus_metrika_cookie=true; spravka=dD0xNzk0NDk2MDYxO2k9ODUuMTE0LjYuMTM0O0Q9QjlCQzYzNjQxRDc4MDg2QTc3ODgzMTY4NDNGNjA2MDkyRkQxN0FDRDZDRUE0NzExOTk0NzcxREE3MEE0MjEwMThENUExN0UxQjFCRTZCMzg1NDNBRDNDOTI2NTQwQTkzRTNDODY3RDIxQTQyOEE1ODAwN0Y0NTlFQUU4RkMxMTMxQUMwNjM1MDk3NDhBQUQ1OTA4QjVBOUM3NTY4OEJCQTBFRkJBNENDM0E4MDt1PTE3OTQ0OTYwNjE5MDcxNjYyMjg7aD0wNjMzMTBiODYxNDMxZDAzYTAxY2MwYzc0NjhiODNmNQ==; _yasc=lKxOQBPJsEXkQX+rkfgLd2CbIHBjvT6XG1X2YUx+ZtiRxSUb45l26ZDEE3mZJ9LQXWEEyiM/c/Y4HalCtO8=; _ym_d=1794496063")

	request.Header.Add("sec-ch-ua-platform", "Linux")
	request.Header.Add("user-agent", "Mozilla/5.0 (X11; Ubuntu; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/157.0.0.0 Safari/537.36")
	request.Header.Add("x-requested-with", "XMLHttpRequest")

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

	log.Println(response)

	if response.Page.Schedule == nil {
		catchCaptcha := new(captcha)
		if err := json.Unmarshal(data, catchCaptcha); err != nil {
			return nil, err
		}

		if catchCaptcha.Type == "captcha" {
			return nil, errors.New("captcha is catched")
		} else {
			return nil, errors.New("unexpected answer")
		}
	}

	return nil, errors.New("Not yet implemented")
}

func (k *Kp) Name() string {
	return k.name
}
