package api

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type monthDays struct {
	days       [32]bool
	lastDay    bool
	beforeLast bool
}

func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	if repeat == "" {
		return "", errors.New("repeat is empty")
	}

	start, err := time.Parse(dateFormat, dstart)
	if err != nil {
		return "", err
	}

	now = normalizeDate(now)
	start = normalizeDate(start)

	fields := strings.Fields(repeat)
	if len(fields) == 0 {
		return "", errors.New("invalid repeat format")
	}

	var next time.Time

	switch fields[0] {
	case "d":
		next, err = nextByDays(now, start, fields)
	case "y":
		next, err = nextByYears(now, start, fields)
	case "w":
		next, err = nextByWeekdays(now, start, fields)
	case "m":
		next, err = nextByMonthDays(now, start, fields)
	default:
		return "", errors.New("invalid repeat format")
	}
	if err != nil {
		return "", err
	}

	return next.Format(dateFormat), nil
}

func nextDateHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		_, _ = w.Write([]byte("method not allowed"))
		return
	}

	now := time.Now()

	if nowParam := r.FormValue("now"); nowParam != "" {
		parsedNow, err := time.Parse(dateFormat, nowParam)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		now = parsedNow
	}

	next, err := NextDate(now, r.FormValue("date"), r.FormValue("repeat"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte(next))
}

func nextByDays(now, start time.Time, fields []string) (time.Time, error) {
	if len(fields) != 2 {
		return time.Time{}, errors.New("invalid repeat format")
	}

	interval, err := strconv.Atoi(fields[1])
	if err != nil || interval < 1 || interval > 400 {
		return time.Time{}, errors.New("invalid repeat format")
	}

	date := start

	for {
		date = date.AddDate(0, 0, interval)
		if afterNow(date, now) {
			return date, nil
		}
	}
}

func nextByYears(now, start time.Time, fields []string) (time.Time, error) {
	if len(fields) != 1 {
		return time.Time{}, errors.New("invalid repeat format")
	}

	date := start

	for {
		date = date.AddDate(1, 0, 0)
		if afterNow(date, now) {
			return date, nil
		}
	}
}

func nextByWeekdays(now, start time.Time, fields []string) (time.Time, error) {
	if len(fields) != 2 {
		return time.Time{}, errors.New("invalid repeat format")
	}

	weekdays, err := parseWeekdays(fields[1])
	if err != nil {
		return time.Time{}, err
	}

	date := maxDate(now, start)

	for i := 0; i < 7; i++ {
		date = date.AddDate(0, 0, 1)
		if weekdays[weekdayNumber(date)] {
			return date, nil
		}
	}

	return time.Time{}, errors.New("invalid repeat format")
}

func nextByMonthDays(now, start time.Time, fields []string) (time.Time, error) {
	if len(fields) < 2 || len(fields) > 3 {
		return time.Time{}, errors.New("invalid repeat format")
	}

	days, err := parseMonthDays(fields[1])
	if err != nil {
		return time.Time{}, err
	}

	months, err := parseMonths("")
	if err != nil {
		return time.Time{}, err
	}
	if len(fields) == 3 {
		months, err = parseMonths(fields[2])
		if err != nil {
			return time.Time{}, err
		}
	}

	date := maxDate(now, start)

	for i := 0; i < 366*400; i++ {
		date = date.AddDate(0, 0, 1)
		if matchMonthRule(date, days, months) {
			return date, nil
		}
	}

	return time.Time{}, errors.New("invalid repeat format")
}

func parseWeekdays(src string) ([8]bool, error) {
	var weekdays [8]bool

	parts := strings.Split(src, ",")
	for _, part := range parts {
		if part == "" {
			return weekdays, errors.New("invalid repeat format")
		}
		day, err := strconv.Atoi(part)
		if err != nil || day < 1 || day > 7 {
			return weekdays, errors.New("invalid repeat format")
		}
		weekdays[day] = true
	}

	return weekdays, nil
}

func parseMonthDays(src string) (monthDays, error) {
	var result monthDays

	parts := strings.Split(src, ",")
	for _, part := range parts {
		if part == "" {
			return result, errors.New("invalid repeat format")
		}
		day, err := strconv.Atoi(part)
		if err != nil {
			return result, errors.New("invalid repeat format")
		}

		switch {
		case day >= 1 && day <= 31:
			result.days[day] = true
		case day == -1:
			result.lastDay = true
		case day == -2:
			result.beforeLast = true
		default:
			return result, errors.New("invalid repeat format")
		}
	}

	return result, nil
}

func parseMonths(src string) ([13]bool, error) {
	var months [13]bool

	if src == "" {
		for i := 1; i <= 12; i++ {
			months[i] = true
		}
		return months, nil
	}

	parts := strings.Split(src, ",")
	for _, part := range parts {
		if part == "" {
			return months, errors.New("invalid repeat format")
		}
		month, err := strconv.Atoi(part)
		if err != nil || month < 1 || month > 12 {
			return months, errors.New("invalid repeat format")
		}
		months[month] = true
	}

	return months, nil
}

func matchMonthRule(date time.Time, days monthDays, months [13]bool) bool {
	month := int(date.Month())
	if !months[month] {
		return false
	}

	day := date.Day()
	last := daysInMonth(date)

	if days.days[day] {
		return true
	}
	if days.lastDay && day == last {
		return true
	}
	if days.beforeLast && day == last-1 {
		return true
	}

	return false
}

func daysInMonth(date time.Time) int {
	return time.Date(date.Year(), date.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()
}

func weekdayNumber(date time.Time) int {
	wd := int(date.Weekday())
	if wd == 0 {
		return 7
	}
	return wd
}

func normalizeDate(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

func afterNow(date, now time.Time) bool {
	return date.After(now)
}

func maxDate(a, b time.Time) time.Time {
	if a.After(b) {
		return a
	}
	return b
}
