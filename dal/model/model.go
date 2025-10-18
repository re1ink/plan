package model

type Model struct {
	ID        int64 `json:"id" gorm:"primarykey"`
	CreatedAt int64
	UpdatedAt int64
	DeletedAt int64 `gorm:"softDelete:flag"`
}
