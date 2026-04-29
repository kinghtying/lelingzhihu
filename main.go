package main

import (
	"ElderCare/config"
	"ElderCare/controllers"
	"ElderCare/data"
	_ "ElderCare/models"
	_ "ElderCare/routers"

	beego "github.com/beego/beego/v2/server/web"
	"github.com/beego/beego/v2/server/web/filter/cors"
)

func main() {
	config.InitConfig()
	data.InitMongoDB()
	controllers.InitAI()
	beego.InsertFilter("*", beego.BeforeRouter, cors.Allow(&cors.Options{
		AllowAllOrigins: true,
	}))

	beego.Run()
}
