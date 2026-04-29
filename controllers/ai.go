package controllers

import (
	"ElderCare/ai"
	"ElderCare/config"
	"ElderCare/data"
	"ElderCare/models"
	"ElderCare/pkg/custom_error"
	"ElderCare/pkg/response"

	"github.com/beego/beego/v2/client/orm"
	beego "github.com/beego/beego/v2/server/web"
)

type AIController struct {
	beego.Controller
}

// InitAiService 初始化AI服务路由
func InitAI() {
	beego.Router("/ai/getSum", &AIController{}, "post:GetSum")

	if config.LoadConfig.AI.WatchMongoChat {
		go ai.HandleMessages()
		go ai.WatchChanges(data.FastGptChatItems)
		beego.Router("/ai/ws_chat", &AIController{}, "get:HandleWebSocket")
	}
}

// type phone struct {
// 	Phone int `json:"phone"`
// }

// GetSum 获取总结
func (c *AIController) GetSum() {
	res := response.NewResponseBuild()
	// var req phone
	phone := c.GetString("phone")
	var user models.Account
	o := orm.NewOrm()
	if err := o.QueryTable("account").Filter("phone", phone).One(&user); err != nil {
		res.SetCode(custom_error.ClientErrorCode).SetMsg("User not found").Build(&c.Controller)
		return
	}

	// 获取用户与AI的对话记录
	sum, err := ai.GetUserAskInfo(user.Uuid)
	if err != nil {
		res.SetCode(custom_error.SystemErrorCode).SetMsg(err.Error()).Build(&c.Controller)
		return
	}

	// 获取总结
	sumRecord, err := ai.AskAiSumUpInquiry(sum)
	if err != nil {
		res.SetCode(custom_error.SystemErrorCode).SetMsg(custom_error.SystemError).Build(&c.Controller)
		return
	}

	// 清空聊天记录
	if err := ai.ClearChatRecord(user.Uuid); err != nil {
		res.SetCode(custom_error.SystemErrorCode).SetMsg("Failed to clear chat").Build(&c.Controller)
		return
	}

	res.SetCode(custom_error.SuccessCode).SetMsg("success").SetData(sumRecord).Build(&c.Controller)
}

// HandleWebSocket 处理WebSocket连接
func (c *AIController) HandleWebSocket() {
	ai.HandleConnections(&c.Controller)
}
