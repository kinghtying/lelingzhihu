/*
@Time : 2024/5/23 下午8:43
@Author : ljn
@File : response
@Software: GoLand
*/

package response

import (
	"ElderCare/pkg/custom_error"

	beego "github.com/beego/beego/v2/server/web"
)

type BuildResponse interface {
	SetCode(code int) BuildResponse
	SetMsg(msg string) BuildResponse
	SetData(data ...interface{}) BuildResponse
	Build(ctrl *beego.Controller)
	Clear()
}

type ResponseBuild struct {
	code int
	msg  string
	data interface{} // 修改为 interface{} 类型，更通用
}

func NewResponseBuild() *ResponseBuild {
	return &ResponseBuild{}
}

func (r *ResponseBuild) SetCode(code int) BuildResponse {
	r.code = code
	return r
}

func (r *ResponseBuild) SetMsg(msg string) BuildResponse {
	r.msg = msg
	return r
}

func (r *ResponseBuild) SetData(data ...interface{}) BuildResponse {
	// 如果只有一个参数，直接存储；多个参数则存储为切片
	if len(data) == 1 {
		r.data = data[0]
	} else {
		r.data = data
	}
	return r
}

func (r *ResponseBuild) Clear() {
	r.code = 0
	r.msg = ""
	r.data = nil
}

func (r *ResponseBuild) Build(ctrl *beego.Controller) {
	response := map[string]interface{}{
		"code": r.code,
		"msg":  r.msg,
		"data": r.data,
	}

	ctrl.Data["json"] = response
	ctrl.ServeJSON()

	r.Clear()
}

func (r *ResponseBuild) NewBuildJsonError(ctrl *beego.Controller) {
	r.SetCode(custom_error.ClientErrorCode).SetMsg("json error").Build(ctrl)
}

func (r *ResponseBuild) NewBuildSuccess(ctrl *beego.Controller) {
	r.SetCode(custom_error.SuccessCode).SetMsg("success").Build(ctrl)
}
