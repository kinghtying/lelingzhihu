package controllers

import (
	"ElderCare/mock"
	"log"

	beego "github.com/beego/beego/v2/server/web"
)

type MockController struct {
	beego.Controller
}

func (c *MockController) Mock() {
	number, err := c.GetInt("number")
	if err != nil {
		// 处理错误
		log.Println("获取 number 失败:", err)
		return
	}
	mock.LoadMoreEmployeeAccount(number)
	mock.LoadMoreUserAccount(number)
	c.Data["json"] = map[string]interface{}{"message": "模拟数据生成成功", "number": number}
	c.ServeJSON()
}
