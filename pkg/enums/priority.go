package enums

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
