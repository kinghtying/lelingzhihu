package controllers

import (
	"ElderCare/complaints"
	"ElderCare/models"
	"log"

	beego "github.com/beego/beego/v2/server/web"
)

type ComplaintsController struct {
	beego.Controller
}

func (c *ComplaintsController) CreateComplaints() {
	var req models.ComplaintsRE
	if err := c.BindJSON(&req); err != nil {
		log.Println("解析 JSON 失败:", err)
		c.Data["json"] = map[string]interface{}{"message": "请求参数错误", "code": 400}
		c.ServeJSON()
		return
	}
	err := complaints.CreateComplaints(req.Id, req.Kind, req.Detail)
	if err != nil {
		c.Data["json"] = map[string]interface{}{"message": "投诉失败: " + err.Error(), "code": 401}
		c.ServeJSON()
		return
	}

	c.Data["json"] = map[string]interface{}{
		"message": "投诉成功",
		"code":    200,
	}
	c.ServeJSON()
}

func (c *ComplaintsController) FinishComplaints() {
	var req models.Statements
	if err := c.BindJSON(&req); err != nil {
		log.Println("解析 JSON 失败:", err)
		c.Data["json"] = map[string]interface{}{"message": "请求参数错误", "code": 400}
		c.ServeJSON()
		return
	}
	err := complaints.FinishComplaints(req.Id, req.Prove)
	if err != nil {
		c.Data["json"] = map[string]interface{}{"message": "结束失败: " + err.Error(), "code": 401}
		c.ServeJSON()
		return
	}
	c.Data["json"] = map[string]interface{}{
		"message": "结束成功",
		"code":    200,
	}
	c.ServeJSON()
}

func (c *ComplaintsController) ComplaintsQueryALL() {
	page, _ := c.GetInt("page", 1)              // 默认第 1 页
	pageSize, _ := c.GetInt("page_size", 10000) // 默认每页 10 条

	pagination, err := complaints.ComplaintsQueryALL(page, pageSize)
	if err != nil {
		c.Data["json"] = map[string]interface{}{"message": "查询失败: " + err.Error(), "code": 401}
		c.ServeJSON()
		return
	}

	c.Data["json"] = map[string]interface{}{
		"message": "查询成功",
		"code":    200,
		"data":    pagination,
	}
	c.ServeJSON()
}

func (c *ComplaintsController) ComplaintsQueryALLByStatus() {
	status, _ := c.GetInt("status")
	page, _ := c.GetInt("page", 1)              // 默认第 1 页
	pageSize, _ := c.GetInt("page_size", 10000) // 默认每页 10 条
	pagination, err := complaints.ComplaintsQueryALLByStatus(status, page, pageSize)
	if err != nil {
		c.Data["json"] = map[string]interface{}{"message": "查询失败: " + err.Error(), "code": 401}
		c.ServeJSON()
		return
	}

	c.Data["json"] = map[string]interface{}{
		"message": "查询成功",
		"code":    200,
		"data":    pagination,
	}
	c.ServeJSON()
}

func (c *ComplaintsController) QueryAllComplaints() {
	page, _ := c.GetInt("page", 1)              // 默认第 1 页
	pageSize, _ := c.GetInt("page_size", 10000) // 默认每页 10 条
	pagination, err := complaints.QueryAllComplaints(page, pageSize)
	if err != nil {
		c.Data["json"] = map[string]interface{}{"message": "查询失败: " + err.Error(), "code": 401}
		c.ServeJSON()
		return
	}

	c.Data["json"] = map[string]interface{}{
		"message": "查询成功",
		"code":    200,
		"data":    pagination,
	}
	c.ServeJSON()

}
