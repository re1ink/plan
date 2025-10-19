package enums

import "image/color"

// Priority 表示优先级枚举
type Priority uint8

const (
	PriorityHigh Priority = iota
	PriorityNormal
	PriorityLow

	PriorityHighStr   = "High"
	PriorityNormalStr = "Normal"
	PriorityLowStr    = "Low"
)

var (
	PriorityStrOptions = []string{PriorityHighStr, PriorityNormalStr, PriorityLowStr}
)

func (p Priority) String() string {
	switch p {
	case PriorityHigh:
		return PriorityHighStr
	case PriorityNormal:
		return PriorityNormalStr
	case PriorityLow:
		return PriorityLowStr
	default:
		return PriorityLowStr
	}
}

func (p Priority) Color() color.Color {
	switch p {
	case PriorityHigh:
		return color.RGBA{R: 0xFF, G: 0x00, B: 0x00, A: 0xFF}
	case PriorityNormal:
		return color.RGBA{R: 0x00, G: 0x00, B: 0xFF, A: 0xFF}
	case PriorityLow:
		return color.RGBA{R: 0x00, G: 0x80, B: 0x00, A: 0xFF}
	default:
		return color.RGBA{R: 0x00, G: 0x80, B: 0x00, A: 0xFF}
	}
}

func ParsePriority(s string) Priority {
	switch s {
	case PriorityHighStr:
		return PriorityHigh
	case PriorityNormalStr:
		return PriorityNormal
	case PriorityLowStr:
		return PriorityLow
	default:
		return PriorityLow
	}
}
