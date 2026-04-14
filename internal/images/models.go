package images

import (
	"time"

	"github.com/google/uuid"
)

type ImageStatus string

const (
	StatusPending   ImageStatus = "PENDING"
	StatusCompleted ImageStatus = "COMPLETED"
	StatusFailed    ImageStatus = "FAILED"
)

type Image struct {
	Id        uuid.UUID `gorm:"column:id;primaryKey"`
	Key       string    `gorm:"column:key;unique"`
	UserId    uint      `gorm:"column:user_id"`
	Status    string    `gorm:"column:status;type:varchar(20);not null;default:'PENDING'"`
	Size      int64
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt time.Time `gorm:"column:updated_at;autoUpdateTime:milli"`
	DeletedAt time.Time
}
