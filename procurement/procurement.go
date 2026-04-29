package procurement

import (
	"ElderCare/models"
	"math"
	"time"

	"github.com/beego/beego/v2/client/orm"
)

func CreateProcurement(uuid string, detail string) error {
	o := orm.NewOrm()
	var user models.Account
	err := o.QueryTable("Account").Filter("uuid", uuid).One(&user)
	if err != nil {
		return err
	}
	procurement := models.Procurement{
		User:       uuid,
		Username:   user.Username,
		Userhome:   user.HomeAddr,
		Userphone:  user.Phone,
		Detail:     detail,
		CreateTime: time.Now().Format("2006-01-02 15:04:05"),
		Status:     0,
	}
	_, err = o.Insert(&procurement)
	return err
}

func Takeorders(id int, uuid string) error {
	o := orm.NewOrm()
	var employee models.Account
	orm.NewOrm().QueryTable("Account").Filter("uuid", uuid).All(&employee)

	_, err := o.QueryTable("Procurement").
		Filter("id", id). // 修正字段名
		Update(orm.Params{

			"Status":        1,    // 更新状态
			"Employee":      uuid, // 更新员工 UUID
			"Employeename":  employee.Username,
			"Employeephone": employee.Phone,
		})

	return err
}

func Statements(id int, prove string) error {
	o := orm.NewOrm()
	_, err := o.QueryTable("Procurement").
		Filter("id", id). // 修正字段名
		Update(orm.Params{
			"Status":     2, // 更新状态
			"Prove":      prove,
			"FinishTime": time.Now().Format("2006-01-02 15:04:05"),
		})
	return err
}

func GetProcurementByUser(uuid string) ([]models.Procurement, error) {
	o := orm.NewOrm()
	var procurement []models.Procurement
	_, err := o.QueryTable("Procurement").Filter("User", uuid).All(&procurement)
	return procurement, err
}

func GetProcurementByEmployee(uuid string) ([]models.Procurement, error) {
	o := orm.NewOrm()
	var procurement []models.Procurement
	_, err := o.QueryTable("Procurement").Filter("Employee", uuid).All(&procurement)
	return procurement, err
}

func ProcurementQuery(page int, pageSize int) (*models.Pagination, error) {
	o := orm.NewOrm()
	qs := o.QueryTable("Procurement").Filter("Status", 0)
	totalCount, err := qs.Count()
	if err != nil {
		return nil, err
	}

	// 计算总页数
	totalPage := int(math.Ceil(float64(totalCount) / float64(pageSize)))

	// 计算偏移量
	offset := (page - 1) * pageSize
	var result []*models.Procurement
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

// 根据页码、每页大小、UUID和状态查询采购信息
// 创建ORM对象
func QueryProcurement(page int, pageSize int, uuid string, status int) (*models.Pagination, error) {
	// 查询Procurement表，根据状态和UUID过滤
	o := orm.NewOrm()
	// 统计符合条件的记录数
	qs := o.QueryTable("Procurement").Filter("Status", status).Filter("Employee", uuid)
	totalCount, err := qs.Count()
	if err != nil {
		return nil, err
	}

	// 计算总页数
	totalPage := int(math.Ceil(float64(totalCount) / float64(pageSize)))

	// 计算偏移量
	offset := (page - 1) * pageSize
	var result []*models.Procurement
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

func QueryProcurementUser(page int, pageSize int, uuid string, status int) (*models.Pagination, error) {
	// 查询Procurement表，根据状态和UUID过滤
	o := orm.NewOrm()
	// 统计符合条件的记录数
	qs := o.QueryTable("Procurement").Filter("Status", status).Filter("User", uuid)
	totalCount, err := qs.Count()
	if err != nil {
		return nil, err
	}

	// 计算总页数
	totalPage := int(math.Ceil(float64(totalCount) / float64(pageSize)))

	// 计算偏移量
	offset := (page - 1) * pageSize
	var result []*models.Procurement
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

func QueryProcurementUserAll(page int, pageSize int, uuid string) (*models.Pagination, error) {
	// 查询Procurement表，根据状态和UUID过滤
	o := orm.NewOrm()
	// 统计符合条件的记录数
	qs := o.QueryTable("Procurement").Filter("User", uuid)
	totalCount, err := qs.Count()
	if err != nil {
		return nil, err
	}

	// 计算总页数
	totalPage := int(math.Ceil(float64(totalCount) / float64(pageSize)))

	// 计算偏移量
	offset := (page - 1) * pageSize
	var result []*models.Procurement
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

func QueryProcurementUserstatus(page int, pageSize int, uuid string) (*models.Pagination, error) {

	o := orm.NewOrm()
	// 统计符合条件的记录数
	qs := o.QueryTable("Procurement").Filter("User", uuid).Filter("Status__in", 0, 1)
	totalCount, err := qs.Count()
	if err != nil {
		return nil, err
	}

	// 计算总页数
	totalPage := int(math.Ceil(float64(totalCount) / float64(pageSize)))

	// 计算偏移量
	offset := (page - 1) * pageSize
	var result []*models.Procurement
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

func QueryProcurementUserfinish(page int, pageSize int, uuid string) (*models.Pagination, error) {
	o := orm.NewOrm()
	// 统计符合条件的记录数
	qs := o.QueryTable("Procurement").Filter("User", uuid).Filter("Status", 2)
	totalCount, err := qs.Count()
	if err != nil {
		return nil, err
	}

	// 计算总页数
	totalPage := int(math.Ceil(float64(totalCount) / float64(pageSize)))

	// 计算偏移量
	offset := (page - 1) * pageSize
	var result []*models.Procurement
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

func GetProcurement(id int) (models.Procurement, error) {
	o := orm.NewOrm()
	var procurement models.Procurement
	err := o.QueryTable("Procurement").Filter("Id", id).One(&procurement)
	return procurement, err
}

func QueryAllProcurement(page int, pageSize int) (*models.Pagination, error) {

	o := orm.NewOrm()
	// 统计符合条件的记录数
	qs := o.QueryTable("Procurement")
	totalCount, err := qs.Count()
	if err != nil {
		return nil, err
	}

	// 计算总页数
	totalPage := int(math.Ceil(float64(totalCount) / float64(pageSize)))

	// 计算偏移量
	offset := (page - 1) * pageSize
	var result []*models.Procurement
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
