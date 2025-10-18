package model

import (
	"plan/pkg/utils/uuidx"
	"time"
)

type Model struct {
	ID        int64 `json:"id" gorm:"primarykey"`
	CreatedAt int64
	UpdatedAt int64
	DeletedAt int64 `gorm:"softDelete:flag"`
}

func NewModel() Model {
	snowFlakeID, _ := uuidx.NewSnowFlakeID()
	return Model{
		ID:        snowFlakeID,
		CreatedAt: time.Now().UnixMilli(),
		UpdatedAt: time.Now().UnixMilli(),
		DeletedAt: 0,
	}
}
