package enums

type Status uint8

const (
	StatusRunning Status = iota
	StatusPending
	StatusFinished
)
