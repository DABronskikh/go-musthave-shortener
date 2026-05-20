package repository

import "github.com/DABronskikh/go-musthave-shortener/internal/dto"

type ShortUrlRepository interface {
	Create(userUrl string) (dto.ShortURL, error)
	FindById(id string) (dto.ShortURL, error)
}
