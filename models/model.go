package models

import (
	"github.com/beego/beego/v2/client/orm"
	_ "github.com/go-sql-driver/mysql"
)

// Account 表对应的结构体
type Account struct {
	Id         int    `orm:"column(id);auto"`
	Username   string `orm:"column(username);size(255);null"`
	Password   string `orm:"column(password);size(255);null"`
	Role       string `orm:"column(role);size(20);null"`
	Uuid       string `orm:"column(uuid);size(255);null"`
	Sex        string `orm:"column(sex);size(255);null"`
	Phone      string `orm:"column(phone);size(11);null"`
	HomeAddr   string `orm:"column(home_addr);size(255);null"`
	Age        int    `orm:"column(age);null"`
	CreateTime string `orm:"column(create_time);size(255);null"`
	Status     bool   `orm:"column(status);null"`
}

// procurement 表对应的结构体
type Procurement struct {
	Id            int    `orm:"column(id);auto"`
	User          string `orm:"column(user);size(255);null"`
	Username      string `orm:"column(username);size(255);null"`
	Userhome      string `orm:"column(userhome);size(255);null"`
	Userphone     string `orm:"column(userphone);size(11);null"`
	Employee      string `orm:"column(employee);size(255);null"`
	Employeename  string `orm:"column(employeename);size(255);null"`
	Employeephone string `orm:"column(employeephone);size(11);null"`
	Detail        string `orm:"column(detail);size(2000);null"`
	CreateTime    string `orm:"column(create_time);size(255);null"`
	FinishTime    string `orm:"column(finish_time);size(255);null"`
	Prove         string `orm:"column(prove);size(255);null"`
	Status        int    `orm:"column(status);null"`
}

// chaperoned 表对应的结构体
type Chaperoned struct {
	Id            int    `orm:"column(id);auto"`
	User          string `orm:"column(user);size(255);null"`
	Username      string `orm:"column(username);size(255);null"`
	Time          string `orm:"column(time);size(255);null"`
	Phone         string `orm:"column(phone);size(11);null"`
	Home          string `orm:"column(home);size(11);null"`
	Employee      string `orm:"column(employee);size(255);null"`
	Employeename  string `orm:"column(employeename);size(255);null"`
	Employeephone string `orm:"column(employeephone);size(11);null"`
	Deatail       string `orm:"column(detail);size(2000);null"`
	Videohash     string `orm:"column(videohash);size(255);null"`
	CreateTime    string `orm:"column(create_time);size(255);null"`
	FinishTime    string `orm:"column(finish_time);size(255);null"`
	Status        int    `orm:"column(status);null"`
}

type Process struct {
	Id        int    `orm:"column(id);auto"`             // 主键 ID
	Numbering int    `orm:"column(numbering);null"`      // 订单编号
	Hash      string `orm:"column(hash);size(255);null"` // 图片 hash

}

type Score struct {
	Id          int    `orm:"column(id);auto"`           // 主键 ID
	OrderNumber int    `orm:"column(order_number);null"` // 订单编号
	UUID        string `orm:"column(uuid);size(255);null"`
	Score       int    `orm:"column(score);null"`
	Status      int    `orm:"column(status);null"`
}

type Complaints struct {
	Id          int    `orm:"column(id);auto"`           // 主键 ID
	OrderNumber int    `orm:"column(order_number);null"` // 订单编号
	Kind        int    `orm:"column(type);null"`         // 投诉类型
	Detail      string `orm:"column(detail);size(2000);null"`
	Status      int    `orm:"column(status);null"`
	Video       string `orm:"column(video);size(255);null"`
}

func init() {
	// 注册数据库驱动
	orm.RegisterDriver("mysql", orm.DRMySQL)

	// 注册默认数据库
	orm.RegisterDataBase("default", "mysql", "root:密码@tcp(localhost:3306)/eldercare?charset=utf8mb4")

	// 注册模型
	orm.RegisterModel(new(Account), new(Procurement), new(Chaperoned), new(Process), new(Score), new(Complaints))
}
