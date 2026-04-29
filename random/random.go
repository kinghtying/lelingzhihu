package random

import (
	"ElderCare/models"
	"errors"
	"math/rand"
	"time"

	"github.com/beego/beego/v2/client/orm"
)

// GetRandomActiveEmployee 随机挑选一个 status 为 true 的员工
func GetRandomActiveEmployee() (*models.Account, error) {
	o := orm.NewOrm()

	// 查询所有 status 为 true 的员工
	var employees []models.Account
	_, err := o.QueryTable("Account").Filter("role", "employee").Filter("status", true).All(&employees)
	if err != nil {
		return nil, errors.New("查询员工失败: " + err.Error())
	}

	// 如果没有符合条件的员工，返回错误
	if len(employees) == 0 {
		return nil, errors.New("没有活跃的员工")
	}

	// 随机选择一个员工
	rand.Seed(time.Now().UnixNano()) // 初始化随机种子
	randomIndex := rand.Intn(len(employees))
	return &employees[randomIndex], nil
}
