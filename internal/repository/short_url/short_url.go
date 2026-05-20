package short_url

import (
	"math/rand"
	"net/url"
	"time"

	"github.com/DABronskikh/go-musthave-shortener/internal/apperror"
	"github.com/DABronskikh/go-musthave-shortener/internal/dto"
)

type Storage struct {
	urlData map[string]dto.ShortURL
}

func NewStorage() *Storage {
	return &Storage{
		urlData: make(map[string]dto.ShortURL),
	}
}

func (s *Storage) Create(userURL string) (dto.ShortURL, error) {

	//_, err := url.ParseRequestURI(userURL)
	//if err == nil {
	//	return dto.ShortURL{}, apperror.ErrInvalidUrlFormat
	//}

	shortID := s.getRandomID()
	newShortURL := url.URL{
		Host:   "localhost:8080",
		Path:   shortID,
		Scheme: "http",
	}
	shortURL := dto.ShortURL{
		ID:       shortID,
		ShortURL: newShortURL.String(),
		FullURL:  userURL,
	}
	s.urlData[shortID] = shortURL
	return shortURL, nil
}

func (s *Storage) FindById(id string) (dto.ShortURL, error) {
	shortUrl, ok := s.urlData[id]
	if !ok {
		return shortUrl, apperror.ErrShortURLNotFound
	}
	return shortUrl, nil
}

func (s *Storage) getRandomID() string {
	symbols := []rune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789")
	idLength := 8
	rnd := rand.New(rand.NewSource(time.Now().UnixNano()))

	id := make([]rune, idLength)
	for i := range id {
		id[i] = symbols[rnd.Intn(len(symbols))]
	}
	return string(id)
}
