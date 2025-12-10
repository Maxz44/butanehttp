package main

import (
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os/exec"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func main() {
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Post("/butane", func(w http.ResponseWriter, r *http.Request) {
		f, _, err := r.FormFile("file")
		if err != nil {
			slog.Error(err.Error())
			w.WriteHeader(500)
			w.Write([]byte(err.Error()))
			return
		}
		content, err := io.ReadAll(f)
		if err != nil {
			slog.Error(err.Error())
			w.WriteHeader(500)
			w.Write([]byte(err.Error()))
			return
		}
		cmd := exec.Command("butane")
		cmd.Stdin = strings.NewReader(string(content))
		var out strings.Builder
		cmd.Stdout = &out
		err = cmd.Run()
		if err != nil {
			slog.Error(err.Error())
			w.WriteHeader(500)
			w.Write([]byte(err.Error()))
			return
		}
		w.Write([]byte(out.String()))
	})
	fmt.Println("Listening on port 8080")
	http.ListenAndServe(":8080", r)
}
