package convert

import types "plan/ui"

func PriorityConvert(s string) uint8 {
	if s == types.PriorityHigh {
		return 1
	} else if s == types.PriorityNormal {
		return 2
	} else {
		return 3
	}
}
