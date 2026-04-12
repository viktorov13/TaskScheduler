package db

import (
	"database/sql"
	"strconv"
	"time"
)

const tasksLimit = 50

func Tasks(limit int, search string) ([]*Task, error) {
	if limit <= 0 {
		limit = tasksLimit
	}

	var (
		rows *sql.Rows
		err  error
	)

	switch {
	case search == "":
		rows, err = DB.Query(`
			SELECT id, date, title, comment, repeat
			FROM scheduler
			ORDER BY date, id
			LIMIT ?
		`, limit)

	default:
		if date, parseErr := time.Parse("02.01.2006", search); parseErr == nil {
			rows, err = DB.Query(`
				SELECT id, date, title, comment, repeat
				FROM scheduler
				WHERE date = ?
				ORDER BY date, id
				LIMIT ?
			`, date.Format(dateFormat), limit)
		} else {
			pattern := "%" + search + "%"
			rows, err = DB.Query(`
				SELECT id, date, title, comment, repeat
				FROM scheduler
				WHERE title LIKE ? OR comment LIKE ?
				ORDER BY date, id
				LIMIT ?
			`, pattern, pattern, limit)
		}
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks := make([]*Task, 0)

	for rows.Next() {
		var task Task
		var id int64

		err = rows.Scan(&id, &task.Date, &task.Title, &task.Comment, &task.Repeat)
		if err != nil {
			return nil, err
		}

		task.ID = strconv.FormatInt(id, 10)
		tasks = append(tasks, &task)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return tasks, nil
}
