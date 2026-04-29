package controllers

import (
	"ElderCare/models"
	"ElderCare/procurement"
	"log"

	beego "github.com/beego/beego/v2/server/web"
)

type ProcurementController struct {
	beego.Controller
}

func (c *ProcurementController) CreateProcurement() {
	var req models.CreateProcurementRequest
	if err := c.BindJSON(&req); err != nil {
		log.Println("解析 JSON 失败:", err)
		c.Data["json"] = map[string]interface{}{"message": "请求参数错误", "code": 400}
		c.ServeJSON()
		return
	}
	err := procurement.CreateProcurement(req.UserUUID, req.Detail)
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

func (c *ProcurementController) Takeorders() {
	var req models.Takeorders
	if err := c.BindJSON(&req); err != nil {
		log.Println("解析 JSON 失败:", err)
		c.Data["json"] = map[string]interface{}{"message": "请求参数错误", "code": 400}
		c.ServeJSON()
		return
	}

	err := procurement.Takeorders(req.Id, req.Uuid)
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

func (c *ProcurementController) Statements() {
	var req models.Statements
	if err := c.BindJSON(&req); err != nil {
		log.Println("解析 JSON 失败:", err)
		c.Data["json"] = map[string]interface{}{"message": "请求参数错误", "code": 400}
		c.ServeJSON()
		return
	}
	err := procurement.Statements(req.Id, req.Prove)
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

func (c *ProcurementController) ProcurementQuery() {
	page, _ := c.GetInt("page", 1)              // 默认第 1 页
	pageSize, _ := c.GetInt("page_size", 10000) // 默认每页 10 条
	pagination, err := procurement.ProcurementQuery(page, pageSize)

	if err != nil {
		c.Data["json"] = map[string]interface{}{"message": "查询失败" + err.Error(), "code": 401}
		c.ServeJSON()
		return
	}

	// 返回分页结果
	c.Data["json"] = pagination
	c.ServeJSON()
}

func (c *ProcurementController) QueryProcurement() {
	uuid := c.GetString("uuid")
	status, _ := c.GetInt("status")
	page, _ := c.GetInt("page", 1)              // 默认第 1 页
	pageSize, _ := c.GetInt("page_size", 10000) // 默认每页 10 条
	pagination, err := procurement.QueryProcurement(page, pageSize, uuid, status)

	if err != nil {
		c.Data["json"] = map[string]interface{}{"message": "查询失败" + err.Error(), "code": 401}
		c.ServeJSON()
		return
	}

	// 返回分页结果
	c.Data["json"] = pagination
	c.ServeJSON()
}

func (c *ProcurementController) GetProcurement() {
	id, err := c.GetInt("id")
	if err != nil {
		c.Data["json"] = map[string]interface{}{"message": "查询失败" + err.Error(), "code": 401}
		c.ServeJSON()
		return
	}

	procurement, err := procurement.GetProcurement(id)

	if err != nil {
		c.Data["json"] = map[string]interface{}{"message": "查询失败" + err.Error(), "code": 401}
		c.ServeJSON()
		return
	}
	c.Data["json"] = procurement
	c.ServeJSON()
}
func (c *ProcurementController) QueryProcurementUser() {
	uuid := c.GetString("uuid")
	status, _ := c.GetInt("status")
	page, _ := c.GetInt("page", 1)              // 默认第 1 页
	pageSize, _ := c.GetInt("page_size", 10000) // 默认每页 10 条
	pagination, err := procurement.QueryProcurementUser(page, pageSize, uuid, status)

	if err != nil {
		c.Data["json"] = map[string]interface{}{"message": "查询失败" + err.Error(), "code": 401}
		c.ServeJSON()
		return
	}

	// 返回分页结果
	c.Data["json"] = pagination
	c.ServeJSON()
}

func (c *ProcurementController) QueryProcurementUserAll() {
	uuid := c.GetString("uuid")
	page, _ := c.GetInt("page", 1)              // 默认第 1 页
	pageSize, _ := c.GetInt("page_size", 10000) // 默认每页 10 条
	pagination, err := procurement.QueryProcurementUserAll(page, pageSize, uuid)

	if err != nil {
		c.Data["json"] = map[string]interface{}{"message": "查询失败" + err.Error(), "code": 401}
		c.ServeJSON()
		return
	}

	// 返回分页结果
	c.Data["json"] = pagination
	c.ServeJSON()
}
func (c *ProcurementController) QueryProcurementUserstatus() {
	uuid := c.GetString("uuid")
	page, _ := c.GetInt("page", 1)              // 默认第 1 页
	pageSize, _ := c.GetInt("page_size", 10000) // 默认每页 10 条
	pagination, err := procurement.QueryProcurementUserstatus(page, pageSize, uuid)

	if err != nil {
		c.Data["json"] = map[string]interface{}{"message": "查询失败" + err.Error(), "code": 401}
		c.ServeJSON()
		return
	}

	// 返回分页结果
	c.Data["json"] = pagination
	c.ServeJSON()
}

func (c *ProcurementController) QueryProcurementUserfinish() {
	uuid := c.GetString("uuid")
	page, _ := c.GetInt("page", 1)              // 默认第 1 页
	pageSize, _ := c.GetInt("page_size", 10000) // 默认每页 10 条
	pagination, err := procurement.QueryProcurementUserfinish(page, pageSize, uuid)

	if err != nil {
		c.Data["json"] = map[string]interface{}{"message": "查询失败" + err.Error(), "code": 401}
		c.ServeJSON()
		return
	}

	// 返回分页结果
	c.Data["json"] = pagination
	c.ServeJSON()
}

func (c *ProcurementController) QueryAllProcurement() {
	page, _ := c.GetInt("page", 1)              // 默认第 1 页
	pageSize, _ := c.GetInt("page_size", 10000) // 默认每页 10 条
	pagination, err := procurement.QueryAllProcurement(page, pageSize)

	if err != nil {
		c.Data["json"] = map[string]interface{}{"message": "查询失败" + err.Error(), "code": 401}
		c.ServeJSON()
		return
	}

	// 返回分页结果
	c.Data["json"] = pagination
	c.ServeJSON()
}
