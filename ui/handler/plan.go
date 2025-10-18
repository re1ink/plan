package handler

import (
	"fmt"
	"plan/dal/model"
	"plan/dal/sqlite/plan"
	types "plan/ui"
	"plan/ui/util/convert"
	"plan/ui/util/uuidx"
	"time"
)

func AddPlan(title, content, priority, deadline string) error {
	snowFlakeID, _ := uuidx.NewSnowFlakeID()
	layout := "2006/01/02"
	t, err := time.ParseInLocation(layout, deadline, time.Local)
	if err != nil {
		fmt.Printf("日期解析失败: %v\n", err)
		return err
	}
	newPlan := model.Plan{
		Model: model.Model{
			ID:        snowFlakeID,
			CreatedAt: time.Now().UnixMilli(),
			UpdatedAt: time.Now().UnixMilli(),
			DeletedAt: 0,
		},
		Title:    title,
		Content:  content,
		Priority: convert.PriorityConvert(priority),
		Status:   types.StatusRunning,
		EndAt:    t.UnixMilli(),
	}
	plan.Add(newPlan)
	return nil
}
