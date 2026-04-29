package score

import (
	"ElderCare/models"
	"errors"

	"github.com/beego/beego/v2/client/orm"
)

func Scoring(id int, score int, status int) error {
	o := orm.NewOrm()

	// 根据 status 处理不同的逻辑
	if status == 0 {
		// 处理 procurement 评价
		var procurement models.Procurement
		err := o.QueryTable("procurement").Filter("id", id).One(&procurement)
		if err != nil {
			return err
		}
		var existingScore models.Score
		o.QueryTable("score").Filter("uuid", procurement.Employee).Filter("OrderNumber", id).Filter("status", status).One(&existingScore)
		if existingScore.UUID != "" {
			return errors.New("repeat")
		}

		newScore := models.Score{
			UUID:        procurement.Employee,
			OrderNumber: id,
			Score:       score,
			Status:      status,
		}
		_, err = o.Insert(&newScore)
		return err
	} else {
		// 处理 chaperon 评价
		var chaperon models.Chaperoned
		err := o.QueryTable("chaperoned").Filter("id", id).One(&chaperon)
		if err != nil {
			return err
		}
		var existingScore models.Score
		o.QueryTable("score").Filter("uuid", chaperon.Employee).Filter("OrderNumber", id).Filter("status", status).One(&existingScore)
		if existingScore.UUID != "" {
			return errors.New("repeat")
		}

		newScore := models.Score{
			UUID:        chaperon.Employee,
			OrderNumber: id,
			Score:       score,
			Status:      status,
		}
		_, err = o.Insert(&newScore)
		return err
	}
}

func GetScore(uuid string, status int) (float64, error) {
	o := orm.NewOrm()
	var scores []models.Score
	_, err := o.QueryTable("score").Filter("uuid", uuid).Filter("status", status).All(&scores)
	if err != nil {
		return 0, err
	}

	if len(scores) == 0 {
		return 0, nil // 如果没有分数，返回0
	}

	var totalScore int
	for _, score := range scores {
		totalScore += score.Score
	}

	// 将 totalScore 转换为 float64 后再计算平均分
	averageScore := float64(totalScore) / float64(len(scores))
	return averageScore, nil
}
