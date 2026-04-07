package images

import (
	"time"

	"github.com/google/uuid"
)

type Image struct {
	Id        uuid.UUID `gorm:"column:id;primaryKey"`
	Filename  string
	Key       string    `gorm:"column:key"`
	UserId    uint      `gorm:"column:user_id"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt time.Time `gorm:"column:updated_at;autoUpdateTime:milli"`
}
