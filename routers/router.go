package routers

import (
	"ElderCare/controllers"

	beego "github.com/beego/beego/v2/server/web"
)

func init() {
	beego.Router("/mock", &controllers.MockController{}, "get:Mock")
	beego.Router("/login", &controllers.USerController{}, "post:Login")
	beego.Router("/loginAdmin", &controllers.USerController{}, "post:LoginAdmin")

	beego.Router("/createProcurement", &controllers.ProcurementController{}, "post:CreateProcurement")
	beego.Router("/takeorders", &controllers.ProcurementController{}, "post:Takeorders")
	beego.Router("/statements", &controllers.ProcurementController{}, "post:Statements")
	beego.Router("/procurementQuery", &controllers.ProcurementController{}, "get:ProcurementQuery")
	beego.Router("/queryProcurement", &controllers.ProcurementController{}, "get:QueryProcurement")
	beego.Router("/getProcurement", &controllers.ProcurementController{}, "get:GetProcurement")
	beego.Router("/queryProcurementUser", &controllers.ProcurementController{}, "get:QueryProcurementUser")
	beego.Router("/queryProcurementUserAll", &controllers.ProcurementController{}, "get:QueryProcurementUserAll")
	beego.Router("/queryProcurementUserstatus", &controllers.ProcurementController{}, "get:QueryProcurementUserstatus")
	beego.Router("/queryProcurementUserfinish", &controllers.ProcurementController{}, "get:QueryProcurementUserfinish")

	//陪护
	beego.Router("/createChaperoned", &controllers.ChaperonedController{}, "post:CreateChaperoned")
	beego.Router("/chaperoned/takeorders", &controllers.ChaperonedController{}, "post:Takeorders")
	beego.Router("/chaperoned/statements", &controllers.ChaperonedController{}, "post:Statements")
	beego.Router("/processUp", &controllers.ChaperonedController{}, "post:ProcessUp") //中途
	beego.Router("/chaperonedQuery", &controllers.ChaperonedController{}, "get:ChaperonedQuery")
	beego.Router("/queryChaperoned", &controllers.ChaperonedController{}, "get:QueryChaperoned")
	beego.Router("/queryChaperonedUser", &controllers.ChaperonedController{}, "get:QueryChaperonedUser")
	beego.Router("/queryChaperonedUserAll", &controllers.ChaperonedController{}, "get:QueryChaperonedUserAll")
	beego.Router("/queryChaperonedUserstatus", &controllers.ChaperonedController{}, "get:QueryChaperonedUserstatus")
	beego.Router("/getProcess", &controllers.ChaperonedController{}, "get:GetProcess")
	beego.Router("/getChaperoned", &controllers.ChaperonedController{}, "get:GetChaperoned")

	beego.Router("/scoring", &controllers.ScoreController{}, "post:Scoring")
	beego.Router("/getScore", &controllers.ScoreController{}, "get:GetScore")

	beego.Router("/createComplaints", &controllers.ComplaintsController{}, "post:CreateComplaints")
	beego.Router("/finishComplaints", &controllers.ComplaintsController{}, "post:FinishComplaints")
	beego.Router("/complaintsQueryALL", &controllers.ComplaintsController{}, "get:ComplaintsQueryALL")
	beego.Router("/complaintsQueryALLByStatus", &controllers.ComplaintsController{}, "get:ComplaintsQueryALLByStatus")

	//api

	beego.Router("/api/mock", &controllers.MockController{}, "get:Mock")
	beego.Router("/api/login", &controllers.USerController{}, "post:Login")
	beego.Router("/api/loginAdmin", &controllers.USerController{}, "post:LoginAdmin")
	beego.Router("/api/queryAllUser", &controllers.USerController{}, "get:QueryAllUser")
	beego.Router("/api/queryAllEP", &controllers.USerController{}, "get:QueryAllEP")

	beego.Router("/api/createProcurement", &controllers.ProcurementController{}, "post:CreateProcurement")
	beego.Router("/api/takeorders", &controllers.ProcurementController{}, "post:Takeorders")
	beego.Router("/api/statements", &controllers.ProcurementController{}, "post:Statements")
	beego.Router("/api/procurementQuery", &controllers.ProcurementController{}, "get:ProcurementQuery")
	beego.Router("/api/queryProcurement", &controllers.ProcurementController{}, "get:QueryProcurement")
	beego.Router("/api/getProcurement", &controllers.ProcurementController{}, "get:GetProcurement")
	beego.Router("/api/queryProcurementUser", &controllers.ProcurementController{}, "get:QueryProcurementUser")
	beego.Router("/api/queryProcurementUserAll", &controllers.ProcurementController{}, "get:QueryProcurementUserAll")
	beego.Router("/api/queryProcurementUserstatus", &controllers.ProcurementController{}, "get:QueryProcurementUserstatus")
	beego.Router("/api/queryProcurementUserfinish", &controllers.ProcurementController{}, "get:QueryProcurementUserfinish")
	beego.Router("/api/queryAllProcurement", &controllers.ProcurementController{}, "get:QueryAllProcurement")

	// 陪护
	beego.Router("/api/createChaperoned", &controllers.ChaperonedController{}, "post:CreateChaperoned")
	beego.Router("/api/chaperoned/takeorders", &controllers.ChaperonedController{}, "post:Takeorders")
	beego.Router("/api/chaperoned/statements", &controllers.ChaperonedController{}, "post:Statements")
	beego.Router("/api/processUp", &controllers.ChaperonedController{}, "post:ProcessUp") //中途
	beego.Router("/api/chaperonedQuery", &controllers.ChaperonedController{}, "get:ChaperonedQuery")
	beego.Router("/api/queryChaperoned", &controllers.ChaperonedController{}, "get:QueryChaperoned")
	beego.Router("/api/queryChaperonedUser", &controllers.ChaperonedController{}, "get:QueryChaperonedUser")
	beego.Router("/api/queryChaperonedUserAll", &controllers.ChaperonedController{}, "get:QueryChaperonedUserAll")
	beego.Router("/api/queryChaperonedUserstatus", &controllers.ChaperonedController{}, "get:QueryChaperonedUserstatus")
	beego.Router("/api/getProcess", &controllers.ChaperonedController{}, "get:GetProcess")
	beego.Router("/api/getChaperoned", &controllers.ChaperonedController{}, "get:GetChaperoned")
	beego.Router("/api/queryAllChaperoned", &controllers.ChaperonedController{}, "get:QueryAllChaperoned")

	beego.Router("/api/scoring", &controllers.ScoreController{}, "post:Scoring")
	beego.Router("/api/getScore", &controllers.ScoreController{}, "get:GetScore")

	beego.Router("/api/createComplaints", &controllers.ComplaintsController{}, "post:CreateComplaints")
	beego.Router("/api/finishComplaints", &controllers.ComplaintsController{}, "post:FinishComplaints")
	beego.Router("/api/complaintsQueryALL", &controllers.ComplaintsController{}, "get:ComplaintsQueryALL")
	beego.Router("/api/complaintsQueryALLByStatus", &controllers.ComplaintsController{}, "get:ComplaintsQueryALLByStatus")
	beego.Router("/api/queryAllComplaints", &controllers.ComplaintsController{}, "get:QueryAllComplaints")
}
