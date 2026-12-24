// A small task list: Go's net/http and html/template, styled with Alloy CSS.
// No JavaScript and no build step: the dialog, the row menus and the forms
// are plain HTML. Tasks live in memory, so a restart starts over.
package main

import (
	"embed"
	"html/template"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
)

//go:embed templates/*.html
var files embed.FS

var pages = template.Must(template.ParseFS(files, "templates/*.html"))

type Task struct {
	ID    int
	Title string
	Done  bool
}

type store struct {
	mu     sync.Mutex
	tasks  []Task
	nextID int
}

var tasks = &store{
	tasks: []Task{
		{1, "Open the menu on this row", false},
		{2, "Add a task with the New task button", false},
		{3, "Read the Alloy CSS docs", true},
	},
	nextID: 4,
}

func (s *store) list() (all []Task, open, done int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	all = append(all, s.tasks...)
	for _, t := range all {
		if t.Done {
			done++
		} else {
			open++
		}
	}
	return all, open, done
}

func (s *store) add(title string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.tasks = append(s.tasks, Task{ID: s.nextID, Title: title})
	s.nextID++
}

func (s *store) toggle(id int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.tasks {
		if s.tasks[i].ID == id {
			s.tasks[i].Done = !s.tasks[i].Done
		}
	}
}

func (s *store) remove(id int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, t := range s.tasks {
		if t.ID == id {
			s.tasks = append(s.tasks[:i], s.tasks[i+1:]...)
			return
		}
	}
}

func taskID(r *http.Request) int {
	id, _ := strconv.Atoi(r.PathValue("id"))
	return id
}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		all, open, done := tasks.list()
		data := map[string]any{"Tasks": all, "Open": open, "Done": done}
		if err := pages.ExecuteTemplate(w, "layout", data); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})

	mux.HandleFunc("POST /tasks", func(w http.ResponseWriter, r *http.Request) {
		if title := strings.TrimSpace(r.FormValue("title")); title != "" {
			tasks.add(title)
		}
		http.Redirect(w, r, "/", http.StatusSeeOther)
	})

	mux.HandleFunc("POST /tasks/{id}/toggle", func(w http.ResponseWriter, r *http.Request) {
		tasks.toggle(taskID(r))
		http.Redirect(w, r, "/", http.StatusSeeOther)
	})

	mux.HandleFunc("POST /tasks/{id}/delete", func(w http.ResponseWriter, r *http.Request) {
		tasks.remove(taskID(r))
		http.Redirect(w, r, "/", http.StatusSeeOther)
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("listening on http://localhost:%s", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
