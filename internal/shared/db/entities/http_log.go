package entities

import (
	"github.com/google/uuid"
	"time"
)

type HttpLog struct {
	BaseEntity
	ID             uuid.UUID `json:"id" gorm:"column:id;type:uuid;default:uuid_generate_v4();primary_key"`
	Method         string    `gorm:"type:varchar(10)" json:"method"`
	URL            string    `gorm:"type:varchar(255)" json:"url"`
	Payload        string    `gorm:"type:json" json:"payload"`
	ResponseStatus int       `json:"response_status"`
	Response       string    `gorm:"type:text" json:"response"`
	CreatedAt      time.Time `json:"created_at" gorm:"column:created_at;autoCreateTime"`
	CreatedBy      string    `json:"created_by" gorm:"column:created_by"`
}

func (HttpLog) TableName() string {
	return "http_log"
}
