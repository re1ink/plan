package model

type Plan struct {
	Model
	Title    string `json:"title"`
	Content  string `json:"content"`
	Priority uint8  `json:"priority"`
	Status   uint8  `json:"status"`
	EndAt    int64  `json:"endAt"`
}
