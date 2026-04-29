package user

import (
	"ElderCare/models"
	"ElderCare/token"
	"math"

	"github.com/beego/beego/v2/client/orm"
)

func Login(phone string, password string) (models.Account, string, error) {
	o := orm.NewOrm()
	var user models.Account
	err := o.QueryTable("Account").Filter("phone", phone).Filter("password", password).One(&user)
	if err != nil {
		return user, "", err
	}
	token := token.TokenF.SaveToken(user.Uuid)
	return user, token, nil
}

func QueryAllUser(page int, pageSize int) (*models.Pagination, error) {

	o := orm.NewOrm()
	// 统计符合条件的记录数
	qs := o.QueryTable("Account").Filter("role", "user")
	totalCount, err := qs.Count()
	if err != nil {
		return nil, err
	}

	// 计算总页数
	totalPage := int(math.Ceil(float64(totalCount) / float64(pageSize)))

	// 计算偏移量
	offset := (page - 1) * pageSize
	var result []*models.Account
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

func QueryAllEP(page int, pageSize int) (*models.Pagination, error) {

	o := orm.NewOrm()
	// 统计符合条件的记录数
	qs := o.QueryTable("Account").Filter("role", "employee")
	totalCount, err := qs.Count()
	if err != nil {
		return nil, err
	}

	// 计算总页数
	totalPage := int(math.Ceil(float64(totalCount) / float64(pageSize)))

	// 计算偏移量
	offset := (page - 1) * pageSize
	var result []*models.Account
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
