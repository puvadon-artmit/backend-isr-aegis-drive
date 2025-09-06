package ports

import "go-hexagonal-architecture/core/domains"

type MediaContentRepository interface {
	CreateMediaContent(MediaContent *domains.MediaContent) error
	GetAll() ([]domains.MediaContent, error)
}
