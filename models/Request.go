package models

type CreateProcurementRequest struct {
	UserUUID string `json:"user_uuid"`
	Detail   string `json:"detail"`
}

type CreateChaperoned struct {
	UserUUID        string `json:"user_uuid"`
	AppointmentTime string `json:"appointment_time"`
	Detail          string `json:"detail"`
}

type Takeorders struct {
	Id   int    `json:"id"`
	Uuid string `json:"uuid"` // 员工 UUID
}

type ProcessRe struct {
	Id   int    `json:"id"`
	Hash string `json:"hash"`
}

type Statements struct {
	Id    int    `json:"id"`    // 采购单 ID
	Prove string `json:"prove"` // 采购单证明
}

type Fen struct {
	Page     int `json:"page"`
	PageSize int `json:"page_size"`
}

type Pagination struct {
	Page       int         `json:"page"`        // 当前页码
	PageSize   int         `json:"page_size"`   // 每页记录数
	TotalCount int         `json:"total_count"` // 总记录数
	TotalPage  int         `json:"total_page"`  // 总页数
	Data       interface{} `json:"data"`        // 当前页的数据
}
type UUID struct {
	UUID string `json:"uuid"` // 用户或员工的 UUID
}

type ID struct {
	Id int `json:"id"`
}

type ScoreRE struct {
	Id     int `json:"id"`
	Score  int `json:"score"`
	Status int `json:"status"`
}

type ComplaintsRE struct {
	Id     int    `json:"id"`
	Detail string `json:"detail"`
	Kind   int    `json:"kind"`
}
