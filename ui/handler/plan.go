package handler

import (
	"fmt"
	"plan/dal/model"
	"plan/dal/sqlite/plan"
	"plan/pkg/enums"
	types "plan/ui"
	"time"
)

func AddPlan(title, content, priority, startTime, endTime string) error {
	st, err := time.ParseInLocation(types.DateFormtF10, startTime, time.Local)
	if err != nil {
		fmt.Printf("start time parse failed: %v\n", err)
		return err
	}
	et, err := time.ParseInLocation(types.DateFormtF10, endTime, time.Local)
	if err != nil {
		fmt.Printf("end time parse failed: %v\n", err)
		return err
	}
	newPlan := model.Plan{
		Model:    model.NewModel(),
		Title:    title,
		Content:  content,
		Priority: uint8(enums.ParsePriority(priority)),
		Status:   uint8(enums.StatusRunning),
		StartAt:  st.UnixMilli(),
		EndAt:    et.UnixMilli(),
	}
	plan.Add(newPlan)
	return nil
}

func EditPlan(item model.Plan) {
	plan.Update(item)
}

func DeletePlan(id int64) {
	plan.Delete(id)
}
