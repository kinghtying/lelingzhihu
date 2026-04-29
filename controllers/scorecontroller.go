package controllers

import (
	"ElderCare/models"
	"ElderCare/score"
	"log"

	beego "github.com/beego/beego/v2/server/web"
)

type ScoreController struct {
	beego.Controller
}

func (c *ScoreController) Scoring() {
	var req models.ScoreRE
	if err := c.BindJSON(&req); err != nil {
		log.Println("解析 JSON 失败:", err)
		c.Data["json"] = map[string]interface{}{"message": "请求参数错误", "code": 400}
		c.ServeJSON()
		return
	}
	err := score.Scoring(req.Id, req.Score, req.Status)
	if err != nil {
		if err.Error() == "repeat" {
			c.Data["json"] = map[string]interface{}{"message": "不能重复评价", "code": 401}
		} else {
			c.Data["json"] = map[string]interface{}{"message": "评价失败: " + err.Error(), "code": 401}
		}
		c.ServeJSON()
		return
	}

	c.Data["json"] = map[string]interface{}{
		"message": "评价成功",
		"code":    200,
	}
	c.ServeJSON()
}

func (c *ScoreController) GetScore() {
	uuid := c.GetString("uuid")

	Pscore, _ := score.GetScore(uuid, 0)
	Cscore, err := score.GetScore(uuid, 1)
	if err != nil {
		c.Data["json"] = map[string]interface{}{"message": "获取评分失败: " + err.Error(), "code": 401}
		c.ServeJSON()
		return
	}
	c.Data["json"] = map[string]interface{}{
		"Pscore": Pscore,
		"Cscore": Cscore,
		"code":   200,
	}
	c.ServeJSON()
}
