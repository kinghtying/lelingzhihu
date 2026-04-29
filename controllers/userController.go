package controllers

import (
	"ElderCare/models"
	"ElderCare/user"
	"log"

	beego "github.com/beego/beego/v2/server/web"
)

type USerController struct {
	beego.Controller
}

func (c *USerController) Login() {
	body := c.Ctx.Input.RequestBody
	log.Println("请求体:", string(body))
	var req models.LoginRequest
	if err := c.BindJSON(&req); err != nil {
		log.Println("解析 JSON 失败:", err)
		c.Data["json"] = map[string]interface{}{"message": "请求参数错误", "code": 400}
		c.ServeJSON()
		return
	}
	user, token, err := user.Login(req.Phone, req.Password)
	if err != nil {
		log.Println("登录失败:", err)
		c.Data["json"] = map[string]interface{}{"message": "登录失败: " + err.Error(), "code": 401}
		c.ServeJSON()
		return
	}

	// 返回成功响应
	c.Data["json"] = map[string]interface{}{
		"message": "登录成功",
		"code":    200,
		"token":   token,
		"data":    user, // 返回用户信息
	}
	c.ServeJSON()
}

func (c *USerController) LoginAdmin() {
	var req models.Admin
	if err := c.BindJSON(&req); err != nil {
		log.Println("解析 JSON 失败:", err)
		c.Data["json"] = map[string]interface{}{"message": "请求参数错误", "code": 400}
		c.ServeJSON()
		return
	}
	if req.Username == "admin" && req.Password == "123456" {
		c.Data["json"] = map[string]interface{}{
			"message": "登录成功",
			"code":    200,
		}
		c.ServeJSON()
	} else {
		c.Data["json"] = map[string]interface{}{"message": "登录失败: ", "code": 401}
		c.ServeJSON()
		return
	}
}

func (c *USerController) QueryAllUser() {
	page, _ := c.GetInt("page", 1)              // 默认第 1 页
	pageSize, _ := c.GetInt("page_size", 10000) // 默认每页 10 条
	pagination, err := user.QueryAllUser(page, pageSize)

	if err != nil {
		c.Data["json"] = map[string]interface{}{"message": "查询失败" + err.Error(), "code": 401}
		c.ServeJSON()
		return
	}

	// 返回分页结果
	c.Data["json"] = pagination
	c.ServeJSON()
}

func (c *USerController) QueryAllEP() {
	page, _ := c.GetInt("page", 1)              // 默认第 1 页
	pageSize, _ := c.GetInt("page_size", 10000) // 默认每页 10 条
	pagination, err := user.QueryAllEP(page, pageSize)

	if err != nil {
		c.Data["json"] = map[string]interface{}{"message": "查询失败" + err.Error(), "code": 401}
		c.ServeJSON()
		return
	}

	// 返回分页结果
	c.Data["json"] = pagination
	c.ServeJSON()
}
