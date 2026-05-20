package repository

import "github.com/DABronskikh/go-musthave-shortener/internal/dto"

type ShortUrlRepository interface {
	FindById(id string) (dto.ShortURL, error)
	Create(userUrl string) (dto.ShortURL, error)
}
