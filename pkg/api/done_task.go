package api

import (
	"errors"
	"net/http"
	"strings"
	"time"
	"todo/pkg/db"
)

func doneTaskHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONWithStatus(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}

	id := strings.TrimSpace(r.FormValue("id"))
	if id == "" {
		writeJSONWithStatus(w, http.StatusBadRequest, map[string]string{"error": "id is required"})
		return
	}

	task, err := db.GetTask(id)
	if err != nil {
		if errors.Is(err, db.ErrTaskNotFound) {
			writeJSONWithStatus(w, http.StatusNotFound, map[string]string{"error": err.Error()})
			return
		}
		writeJSONWithStatus(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	if task.Repeat == "" {
		if err := db.DeleteTask(id); err != nil {
			if errors.Is(err, db.ErrTaskNotFound) {
				writeJSONWithStatus(w, http.StatusNotFound, map[string]string{"error": err.Error()})
				return
			}
			writeJSONWithStatus(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, map[string]string{})
		return
	}

	next, err := NextDate(time.Now(), task.Date, task.Repeat)
	if err != nil {
		writeJSONWithStatus(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	if err := db.UpdateDate(next, id); err != nil {
		if errors.Is(err, db.ErrTaskNotFound) {
			writeJSONWithStatus(w, http.StatusNotFound, map[string]string{"error": err.Error()})
			return
		}
		writeJSONWithStatus(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, map[string]string{})
}
