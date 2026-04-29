package chaperoned

//待定，整体未测，有部分需要讨论
import (
	"ElderCare/constant"
	"ElderCare/models"
	"ElderCare/utils"
	"errors"
	"math"
	"time"

	"github.com/beego/beego/v2/client/orm"
)

func CreateChaperoned(uuid string, appointmentTime string, detail string) error {
	o := orm.NewOrm()
	var user models.Account
	err := o.QueryTable("Account").Filter("uuid", uuid).One(&user)
	if err != nil {
		return err
	}

	chaperoned := models.Chaperoned{
		User:       uuid,
		Username:   user.Username,
		Home:       user.HomeAddr,
		Time:       appointmentTime,
		Phone:      user.Phone,
		Deatail:    detail,
		CreateTime: time.Now().Format("2006-01-02 15:04:05"),
		Status:     0,
	}
	_, err = o.Insert(&chaperoned)
	id := getlastid()

	chaperoned, _ = GetChaperoned(id)
	funcParam := []interface{}{chaperoned.Id, chaperoned.User, chaperoned.Username, chaperoned.Time, chaperoned.Phone, chaperoned.Home, chaperoned.Deatail, chaperoned.CreateTime}
	body := utils.CommonEq("create", constant.ContractName, constant.ContractAddress, constant.Abi, funcParam)
	msg := utils.GetJsonVal(body, "message")

	if msg == "Success" {
		return err
	} else {
		return errors.New("区块链操作失败")
	}

}

func Takeorders(id int, uuid string) error {

	o := orm.NewOrm()
	var employee models.Account
	orm.NewOrm().QueryTable("Account").Filter("uuid", uuid).All(&employee)
	// if !employee.Status { //判断是否为空闲状态
	// 	errors := errors.New("员工状态不正确")
	// 	return errors
	// }

	_, err := o.QueryTable("Chaperoned").
		Filter("id", id). // 修正字段名
		Update(orm.Params{

			"Status":        1,    // 更新状态
			"Employee":      uuid, // 更新员工 UUID
			"Employeename":  employee.Username,
			"Employeephone": employee.Phone,
		})
	orm.NewOrm().QueryTable("Account").Filter("uuid", uuid).
		Update(orm.Params{
			"Status": false,
		})
	chaperoned, _ := GetChaperoned(id)
	funcParam := []interface{}{chaperoned.Id, chaperoned.Employee, chaperoned.Employeename, chaperoned.Employeephone}
	body := utils.CommonEq("takeOrder", constant.ContractName, constant.ContractAddress, constant.Abi, funcParam)
	msg := utils.GetJsonVal(body, "message")

	if msg == "Success" {
		return err
	} else {
		return errors.New("区块链操作失败")
	}
}

func ProcessUp(id int, hash string) error {
	o := orm.NewOrm()
	var chaperoned models.Chaperoned
	orm.NewOrm().QueryTable("Chaperoned").Filter("id", id).All(&chaperoned)
	if chaperoned.Status != 1 {
		errors := errors.New("订单状态不正确")
		return errors
	}
	process := models.Process{
		Numbering: id,

		Hash: hash,
	}
	_, err := o.Insert(&process)
	funcParam := []interface{}{id, hash}
	body := utils.CommonEq("uploadProcess", constant.ContractName, constant.ContractAddress, constant.Abi, funcParam)
	msg := utils.GetJsonVal(body, "message")

	if msg == "Success" {
		return err
	} else {
		return errors.New("区块链操作失败")
	}

}

func Statements(id int, videohash string) error {
	o := orm.NewOrm()
	_, err := o.QueryTable("Chaperoned").Filter("id", id).Update(orm.Params{

		"VideoHash":  videohash,
		"Status":     2, // 更新状态
		"FinishTime": time.Now().Format("2006-01-02 15:04:05"),
	})

	var chaperoned models.Chaperoned
	orm.NewOrm().QueryTable("Chaperoned").Filter("id", id).All(&chaperoned)
	orm.NewOrm().QueryTable("Account").Filter("uuid", chaperoned.Employee).
		Update(orm.Params{
			"Status": true,
		})
	chaperoned, _ = GetChaperoned(id)
	funcParam := []interface{}{chaperoned.Id, chaperoned.Videohash, chaperoned.FinishTime}
	body := utils.CommonEq("finishOrder", constant.ContractName, constant.ContractAddress, constant.Abi, funcParam)
	msg := utils.GetJsonVal(body, "message")

	if msg == "Success" {
		return err
	} else {
		return errors.New("区块链操作失败")
	}
}

func ChaperonedQuery(page int, pageSize int) (*models.Pagination, error) {
	o := orm.NewOrm()
	qs := o.QueryTable("Chaperoned").Filter("Status", 0)
	totalCount, err := qs.Count()
	if err != nil {
		return nil, err
	}

	// 计算总页数
	totalPage := int(math.Ceil(float64(totalCount) / float64(pageSize)))

	// 计算偏移量
	offset := (page - 1) * pageSize
	var result []*models.Chaperoned
	// 查询分页数据
	_, err = qs.Limit(pageSize, offset).All(&result)
	if err != nil {
		return nil, err
	}

	// 返回分页结果
	pagination := &models.Pagination{
		Page:       page,
		PageSize:   pageSize,
		TotalCount: int(totalCount),
		TotalPage:  totalPage,
		Data:       result,
	}
	return pagination, nil
}
func QueryChaperoned(page int, pageSize int, uuid string, status int) (*models.Pagination, error) {
	// 查询Chaperoned表，根据状态和UUID过滤
	o := orm.NewOrm()
	// 统计符合条件的记录数
	qs := o.QueryTable("Chaperoned").Filter("Status", status).Filter("Employee", uuid)
	totalCount, err := qs.Count()
	if err != nil {
		return nil, err
	}

	// 计算总页数
	totalPage := int(math.Ceil(float64(totalCount) / float64(pageSize)))

	// 计算偏移量
	offset := (page - 1) * pageSize
	var result []*models.Chaperoned
	// 查询分页数据
	_, err = qs.Limit(pageSize, offset).All(&result)
	if err != nil {
		return nil, err
	}

	// 返回分页结果
	pagination := &models.Pagination{
		Page:       page,
		PageSize:   pageSize,
		TotalCount: int(totalCount),
		TotalPage:  totalPage,
		Data:       result,
	}
	return pagination, nil
}

func QueryChaperonedUser(page int, pageSize int, uuid string, status int) (*models.Pagination, error) {
	// 查询Chaperoned表，根据状态和UUID过滤
	o := orm.NewOrm()
	// 统计符合条件的记录数
	qs := o.QueryTable("Chaperoned").Filter("Status", status).Filter("User", uuid)
	totalCount, err := qs.Count()
	if err != nil {
		return nil, err
	}

	// 计算总页数
	totalPage := int(math.Ceil(float64(totalCount) / float64(pageSize)))

	// 计算偏移量
	offset := (page - 1) * pageSize
	var result []*models.Chaperoned
	// 查询分页数据
	_, err = qs.Limit(pageSize, offset).All(&result)
	if err != nil {
		return nil, err
	}

	// 返回分页结果
	pagination := &models.Pagination{
		Page:       page,
		PageSize:   pageSize,
		TotalCount: int(totalCount),
		TotalPage:  totalPage,
		Data:       result,
	}
	return pagination, nil
}

func QueryChaperonedUserAll(page int, pageSize int, uuid string) (*models.Pagination, error) {
	// 查询Chaperoned表，根据状态和UUID过滤
	o := orm.NewOrm()
	// 统计符合条件的记录数
	qs := o.QueryTable("Chaperoned").Filter("User", uuid)
	totalCount, err := qs.Count()
	if err != nil {
		return nil, err
	}

	// 计算总页数
	totalPage := int(math.Ceil(float64(totalCount) / float64(pageSize)))

	// 计算偏移量
	offset := (page - 1) * pageSize
	var result []*models.Chaperoned
	// 查询分页数据
	_, err = qs.Limit(pageSize, offset).All(&result)
	if err != nil {
		return nil, err
	}

	// 返回分页结果
	pagination := &models.Pagination{
		Page:       page,
		PageSize:   pageSize,
		TotalCount: int(totalCount),
		TotalPage:  totalPage,
		Data:       result,
	}
	return pagination, nil
}

func QueryChaperonedUserstatus(page int, pageSize int, uuid string) (*models.Pagination, error) {
	// 查询Chaperoned表，根据状态和UUID过滤
	o := orm.NewOrm()
	// 统计符合条件的记录数
	qs := o.QueryTable("Chaperoned").Filter("User", uuid).Filter("Status__in", 0, 1)
	totalCount, err := qs.Count()
	if err != nil {
		return nil, err
	}

	// 计算总页数
	totalPage := int(math.Ceil(float64(totalCount) / float64(pageSize)))

	// 计算偏移量
	offset := (page - 1) * pageSize
	var result []*models.Chaperoned
	// 查询分页数据
	_, err = qs.Limit(pageSize, offset).All(&result)
	if err != nil {
		return nil, err
	}

	// 返回分页结果
	pagination := &models.Pagination{
		Page:       page,
		PageSize:   pageSize,
		TotalCount: int(totalCount),
		TotalPage:  totalPage,
		Data:       result,
	}
	return pagination, nil
}

func GetProcess(id int) ([]models.Process, error) {
	o := orm.NewOrm()
	var process []models.Process                                            // 定义切片
	_, err := o.QueryTable("Process").Filter("Numbering", id).All(&process) // 使用 All 方法查询多条记录
	return process, err
}
func GetChaperoned(id int) (models.Chaperoned, error) {
	o := orm.NewOrm()
	var chaperoned models.Chaperoned
	err := o.QueryTable("Chaperoned").Filter("Id", id).One(&chaperoned)
	return chaperoned, err
}

func QueryAllChaperoned(page int, pageSize int) (*models.Pagination, error) {

	o := orm.NewOrm()
	// 统计符合条件的记录数
	qs := o.QueryTable("Chaperoned")
	totalCount, err := qs.Count()
	if err != nil {
		return nil, err
	}

	// 计算总页数
	totalPage := int(math.Ceil(float64(totalCount) / float64(pageSize)))

	// 计算偏移量
	offset := (page - 1) * pageSize
	var result []*models.Chaperoned
	// 查询分页数据
	_, err = qs.Limit(pageSize, offset).All(&result)
	if err != nil {
		return nil, err
	}

	// 返回分页结果
	pagination := &models.Pagination{
		Page:       page,
		PageSize:   pageSize,
		TotalCount: int(totalCount),
		TotalPage:  totalPage,
		Data:       result,
	}
	return pagination, nil
}

func getlastid() int {
	o := orm.NewOrm()
	var chaperoned models.Chaperoned
	err := o.QueryTable("Chaperoned").OrderBy("-Id").One(&chaperoned)
	if err != nil {
		return 0
	}
	return chaperoned.Id
}
