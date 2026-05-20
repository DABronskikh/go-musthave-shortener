package handler

import (
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/DABronskikh/go-musthave-shortener/internal/apperror"
	"github.com/DABronskikh/go-musthave-shortener/internal/repository"
	"github.com/DABronskikh/go-musthave-shortener/internal/repository/short_url"
)

type Handler struct {
	shortUrl repository.ShortUrlRepository
}

func NewHandler() *Handler {
	return &Handler{
		shortUrl: short_url.NewStorage(),
	}
}

func (h *Handler) Shortener(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		path := strings.Split(r.URL.Path, "/")
		if len(path) != 2 {
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte(apperror.ErrBadRequest.Error()))
			return
		}

		shortURL, e := h.shortUrl.FindById(path[1])
		if e != nil {
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte(apperror.ErrBadRequest.Error()))
			return
		}

		w.Header().Set("Location", shortURL.FullURL)
		w.WriteHeader(http.StatusTemporaryRedirect)

	case http.MethodPost:
		body, err := io.ReadAll(r.Body)
		if err != nil {
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte(err.Error()))
			return
		}

		_, e := url.ParseRequestURI(string(body))
		if e != nil {
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte(apperror.ErrBadRequest.Error()))
			return
		}

		shortUrl, err := h.shortUrl.Create(string(body))
		if e != nil {
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte(apperror.ErrBadRequest.Error()))
			return
		}

		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusCreated)
		w.Write([]byte(shortUrl.ShortURL))
	}
}
