package api

import (
	"net/http"
	"strings"
	"todo/pkg/db"
)

type TasksResponse struct {
	Tasks []*db.Task `json:"tasks"`
}

const tasksLimit = 50

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSONWithStatus(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}

	search := strings.TrimSpace(r.FormValue("search"))

	tasks, err := db.Tasks(tasksLimit, search)
	if err != nil {
		writeJSONWithStatus(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, TasksResponse{
		Tasks: tasks,
	})
}
