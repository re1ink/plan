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

func Update(plan model.Plan) {
	svc.GetDB().Updates(&plan)
}

func Delete(id int64) {
	svc.GetDB().Where("id=?", id).Delete(&model.Plan{})
}
