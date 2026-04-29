package complaints

import (
	"ElderCare/models"
	"errors"
	"math"

	"github.com/beego/beego/v2/client/orm"
)

func CreateComplaints(id int, kind int, detail string) error {
	o := orm.NewOrm()
	// 根据 status 处理不同的逻辑
	if kind == 0 {
		var existingComplaints models.Complaints
		o.QueryTable("complaints").Filter("OrderNumber", id).Filter("kind", kind).One(&existingComplaints)
		if existingComplaints.Detail != "" {
			return errors.New("repeat")
		}
	} else {

		var existingComplaints models.Complaints
		o.QueryTable("complaints").Filter("OrderNumber", id).Filter("kind", kind).One(&existingComplaints)
		if existingComplaints.Detail != "" {
			return errors.New("repeat")
		}
	}
	newScore := models.Complaints{
		OrderNumber: id,
		Detail:      detail,
		Kind:        kind,
		Status:      0,
	}
	_, err := o.Insert(&newScore)
	return err
}

func FinishComplaints(id int, hash string) error {
	o := orm.NewOrm()
	var complaints models.Complaints
	err := o.QueryTable("complaints").Filter("Id", id).One(&complaints)
	if err != nil {
		return err
	}
	complaints.Status = 1
	complaints.Video = hash
	_, err = o.Update(&complaints)
	return err
}

func ComplaintsQueryALL(page int, pageSize int) (*models.Pagination, error) {
	o := orm.NewOrm()
	qs := o.QueryTable("complaints")
	totalCount, err := qs.Count()
	if err != nil {
		return nil, err
	}

	// 计算总页数
	totalPage := int(math.Ceil(float64(totalCount) / float64(pageSize)))

	// 计算偏移量
	offset := (page - 1) * pageSize
	var result []*models.Complaints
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

func ComplaintsQueryALLByStatus(status int, page int, pageSize int) (*models.Pagination, error) {
	o := orm.NewOrm()
	qs := o.QueryTable("complaints").Filter("Status", status)
	totalCount, err := qs.Count()
	if err != nil {
		return nil, err
	}

	// 计算总页数
	totalPage := int(math.Ceil(float64(totalCount) / float64(pageSize)))

	// 计算偏移量
	offset := (page - 1) * pageSize
	var result []*models.Complaints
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

func QueryAllComplaints(page int, pageSize int) (*models.Pagination, error) {
	o := orm.NewOrm()
	qs := o.QueryTable("complaints")
	totalCount, err := qs.Count()
	if err != nil {
		return nil, err
	}

	// 计算总页数
	totalPage := int(math.Ceil(float64(totalCount) / float64(pageSize)))

	// 计算偏移量
	offset := (page - 1) * pageSize
	var result []*models.Complaints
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
