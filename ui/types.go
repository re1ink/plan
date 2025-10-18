package ui

// message
const (
	AddPlanSuccess = "add plan success"
	AddPlanFail    = "add plan fail"
	AddPlan        = "add plan"
	Create         = "create"
	Cancel         = "cancel"
)

// enum
const (
	PriorityHigh   = "High"
	PriorityNormal = "Normal"
	PriorityLow    = "Low"

	StatusRunning  = 0
	StatusPending  = 1
	StatusFinished = 2
)

var (
	PriorityOptions = []string{PriorityHigh, PriorityNormal, PriorityLow}
)
