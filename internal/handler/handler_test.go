package handler

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHandler_Shortener(t *testing.T) {
	type want struct {
		method string
		target string
		body   io.Reader
		code   int
		error  string
	}
	tests := []struct {
		name string
		want want
	}{
		{
			name: "#1. OK",
			want: want{
				method: http.MethodPost,
				target: "/",
				body:   strings.NewReader("https://practicum.yandex.ru/"),
				code:   http.StatusCreated,
			},
		},
		{
			name: "#2. Некорректный запрос. короткий url",
			want: want{
				method: http.MethodGet,
				target: "/",
				body:   nil,
				code:   http.StatusBadRequest,
				error:  "bad request",
			},
		},
		{
			name: "#3. Пустое тело запроса",
			want: want{
				method: http.MethodPost,
				target: "/",
				body:   strings.NewReader(""),
				code:   http.StatusBadRequest,
				error:  "bad request",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequest(tt.want.method, tt.want.target, tt.want.body)
			w := httptest.NewRecorder()
			h := http.HandlerFunc(NewHandler().Shortener)
			h.ServeHTTP(w, request)
			got := w.Result()

			if got.StatusCode != tt.want.code {
				t.Errorf("Expected status code %d, got %d", tt.want.code, w.Code)
			}

			defer got.Body.Close()
			gotBody, err := io.ReadAll(got.Body)
			if err != nil {
				t.Fatal(err)
			}

			if tt.want.error != "" && string(gotBody) != tt.want.error {
				t.Errorf("Expected body %s, got %s", tt.want.error, w.Body.String())
			}
		})
	}
}
