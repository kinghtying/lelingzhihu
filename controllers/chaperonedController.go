package controllers

import (
	"ElderCare/chaperoned"
	"ElderCare/models"
	"log"

	beego "github.com/beego/beego/v2/server/web"
)

type ChaperonedController struct {
	beego.Controller
}

func (c *ChaperonedController) CreateChaperoned() {
	var req models.CreateChaperoned
	if err := c.BindJSON(&req); err != nil {
		log.Println("解析 JSON 失败:", err)
		c.Data["json"] = map[string]interface{}{"message": "请求参数错误", "code": 400}
		c.ServeJSON()
		return
	}
	err := chaperoned.CreateChaperoned(req.UserUUID, req.AppointmentTime, req.Detail)
	if err != nil {
		c.Data["json"] = map[string]interface{}{"message": "下单失败: " + err.Error(), "code": 401}
		c.ServeJSON()
		return
	}

	c.Data["json"] = map[string]interface{}{
		"message": "下单成功",
		"code":    200,
	}
	c.ServeJSON()
}

func (c *ChaperonedController) Takeorders() {
	var req models.Takeorders
	if err := c.BindJSON(&req); err != nil {
		log.Println("解析 JSON 失败:", err)
		c.Data["json"] = map[string]interface{}{"message": "请求参数错误", "code": 400}
		c.ServeJSON()
		return
	}

	err := chaperoned.Takeorders(req.Id, req.Uuid)
	if err != nil {
		c.Data["json"] = map[string]interface{}{"message": "接单失败: " + err.Error(), "code": 401}
		c.ServeJSON()
		return
	}

	c.Data["json"] = map[string]interface{}{
		"message": "接单成功",
		"code":    200,
	}
	c.ServeJSON()
}

func (c *ChaperonedController) ProcessUp() {
	var req models.ProcessRe
	if err := c.BindJSON(&req); err != nil {
		log.Println("解析 JSON 失败:", err)
		c.Data["json"] = map[string]interface{}{"message": "请求参数错误", "code": 400}
		c.ServeJSON()
		return
	}

	err := chaperoned.ProcessUp(req.Id, req.Hash)
	if err != nil {
		c.Data["json"] = map[string]interface{}{"message": "上传失败: " + err.Error(), "code": 401}
		c.ServeJSON()
		return
	}

	c.Data["json"] = map[string]interface{}{
		"message": "上传成功",
		"code":    200,
	}
	c.ServeJSON()
}
func (c *ChaperonedController) Statements() {
	var req models.ProcessRe
	if err := c.BindJSON(&req); err != nil {
		log.Println("解析 JSON 失败:", err)
		c.Data["json"] = map[string]interface{}{"message": "请求参数错误", "code": 400}
		c.ServeJSON()
		return
	}
	err := chaperoned.Statements(req.Id, req.Hash)
	if err != nil {
		c.Data["json"] = map[string]interface{}{"message": "结单失败: " + err.Error(), "code": 401}
		c.ServeJSON()
		return
	}

	c.Data["json"] = map[string]interface{}{
		"message": "结单成功",
		"code":    200,
	}
	c.ServeJSON()
}

func (c *ChaperonedController) ChaperonedQuery() {
	page, _ := c.GetInt("page", 1)              // 默认第 1 页
	pageSize, _ := c.GetInt("page_size", 10000) // 默认每页 10 条
	pagination, err := chaperoned.ChaperonedQuery(page, pageSize)

	if err != nil {
		c.Data["json"] = map[string]interface{}{"message": "查询失败" + err.Error(), "code": 401}
		c.ServeJSON()
		return
	}

	// 返回分页结果
	c.Data["json"] = pagination
	c.ServeJSON()
}

func (c *ChaperonedController) QueryChaperoned() {
	uuid := c.GetString("uuid")
	status, _ := c.GetInt("status")
	page, _ := c.GetInt("page", 1)              // 默认第 1 页
	pageSize, _ := c.GetInt("page_size", 10000) // 默认每页 10 条
	pagination, err := chaperoned.QueryChaperoned(page, pageSize, uuid, status)

	if err != nil {
		c.Data["json"] = map[string]interface{}{"message": "查询失败" + err.Error(), "code": 401}
		c.ServeJSON()
		return
	}

	// 返回分页结果
	c.Data["json"] = pagination
	c.ServeJSON()
}

func (c *ChaperonedController) QueryChaperonedUser() {
	uuid := c.GetString("uuid")
	status, _ := c.GetInt("status")
	page, _ := c.GetInt("page", 1)              // 默认第 1 页
	pageSize, _ := c.GetInt("page_size", 10000) // 默认每页 10 条
	pagination, err := chaperoned.QueryChaperonedUser(page, pageSize, uuid, status)

	if err != nil {
		c.Data["json"] = map[string]interface{}{"message": "查询失败" + err.Error(), "code": 401}
		c.ServeJSON()
		return
	}

	// 返回分页结果
	c.Data["json"] = pagination
	c.ServeJSON()
}

func (c *ChaperonedController) QueryChaperonedUserAll() {
	uuid := c.GetString("uuid")
	page, _ := c.GetInt("page", 1)              // 默认第 1 页
	pageSize, _ := c.GetInt("page_size", 10000) // 默认每页 10 条
	pagination, err := chaperoned.QueryChaperonedUserAll(page, pageSize, uuid)

	if err != nil {
		c.Data["json"] = map[string]interface{}{"message": "查询失败" + err.Error(), "code": 401}
		c.ServeJSON()
		return
	}

	// 返回分页结果
	c.Data["json"] = pagination
	c.ServeJSON()
}

func (c *ChaperonedController) QueryChaperonedUserstatus() {
	uuid := c.GetString("uuid")
	page, _ := c.GetInt("page", 1)              // 默认第 1 页
	pageSize, _ := c.GetInt("page_size", 10000) // 默认每页 10 条
	pagination, err := chaperoned.QueryChaperonedUserstatus(page, pageSize, uuid)

	if err != nil {
		c.Data["json"] = map[string]interface{}{"message": "查询失败" + err.Error(), "code": 401}
		c.ServeJSON()
		return
	}

	// 返回分页结果
	c.Data["json"] = pagination
	c.ServeJSON()
}
func (c *ChaperonedController) GetProcess() {
	id, _ := c.GetInt("id")
	process, err := chaperoned.GetProcess(id)
	if err != nil {
		c.Data["json"] = map[string]interface{}{"message": "查询失败" + err.Error(), "code": 401}
		c.ServeJSON()
		return
	}

	c.Data["json"] = process
	c.ServeJSON()
}

func (c *ChaperonedController) GetChaperoned() {
	id, _ := c.GetInt("id")
	process, err := chaperoned.GetChaperoned(id)
	if err != nil {
		c.Data["json"] = map[string]interface{}{"message": "查询失败" + err.Error(), "code": 401}
		c.ServeJSON()
		return
	}

	c.Data["json"] = process
	c.ServeJSON()
}

func (c *ChaperonedController) QueryAllChaperoned() {
	page, _ := c.GetInt("page", 1)              // 默认第 1 页
	pageSize, _ := c.GetInt("page_size", 10000) // 默认每页 10 条
	pagination, err := chaperoned.QueryAllChaperoned(page, pageSize)

	if err != nil {
		c.Data["json"] = map[string]interface{}{"message": "查询失败" + err.Error(), "code": 401}
		c.ServeJSON()
		return
	}

	// 返回分页结果
	c.Data["json"] = pagination
	c.ServeJSON()
}
