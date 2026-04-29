package models

// type CreateProcurementRequest struct {
// 	UserUUID string `json:"user_uuid"` // 用户 UUID
// 	Detail   string `json:"detail"`    // 采购详情
// }

type ChangeProcurementStatusRequest struct {
	UserUUID     string `json:"user_uuid"`     // 用户 UUID
	EmployeeUUID string `json:"employee_uuid"` // 员工 UUID
	Status       int    `json:"status"`        // 状态值
}

// type UUID struct {
// 	UUID string `json:"uuid"` // 用户或员工的 UUID
// }
