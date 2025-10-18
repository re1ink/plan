package plan

import (
	"plan/dal/model"
	"plan/svc"
)

func Add(plan model.Plan) {
	svc.GetDB().Create(&plan)
}

func GetAll() (plans []model.Plan, err error) {
	result := svc.GetDB().Find(&plans)
	if result.Error != nil {
		return nil, result.Error
	}
	return plans, nil
}
