package storages

import (
	"time"

	"github.com/google/uuid"
)

type Currency struct {
	ID        uuid.UUID
	Code      string
	Rate      float32
	UpdatedAt time.Time
}
