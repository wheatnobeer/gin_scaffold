package request

// CreateCustomerRequest 创建客户请求
type CreateCustomerRequest struct {
	Name           *string `json:"name"`                                             // 姓名（可选）
	PhoneNumber    string  `json:"phone_number" binding:"required"`                  // 手机号（必填）
	CustomerType   *string `json:"customer_type" binding:"omitempty,oneof=企业 个人"`    // 客户类型：企业/个人
	CustomerStatus *string `json:"customer_status" binding:"omitempty,oneof=活跃 不活跃"` // 客户状态：活跃/不活跃
}

// UpdateCustomerRequest 更新客户请求
type UpdateCustomerRequest struct {
	Name           *string `json:"name"`                                             // 姓名（可选）
	PhoneNumber    *string `json:"phone_number"`                                     // 手机号（可选）
	CustomerType   *string `json:"customer_type" binding:"omitempty,oneof=企业 个人"`    // 客户类型：企业/个人
	CustomerStatus *string `json:"customer_status" binding:"omitempty,oneof=活跃 不活跃"` // 客户状态：活跃/不活跃
}

// GetCustomerListRequest 查询客户列表请求
type GetCustomerListRequest struct {
	Page           int     `form:"page" binding:"omitempty,min=1"`              // 页码（默认1）
	PageSize       int     `form:"page_size" binding:"omitempty,min=1,max=100"` // 每页数量（默认10，最大100）
	CustomerType   *string `form:"customer_type"`                               // 客户类型筛选（可选）
	CustomerStatus *string `form:"customer_status"`                             // 客户状态筛选（可选）
	Keyword        *string `form:"keyword"`                                     // 关键词搜索（姓名或手机号）
}
