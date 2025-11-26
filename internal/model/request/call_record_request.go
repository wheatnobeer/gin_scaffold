package request

type GetCallRecordListRequest struct {
	Page       *int   `form:"page"`        // 页码，可选
	PageSize   *int   `form:"pageSize"`    // 每页数量，可选
	Userid     string `form:"user_id"`     // 用户ID
	CustomerId string `form:"customer_id"` // 客户ID
	StartTime  string `form:"start_time"`  // 开始时间，非必填
	EndTime    string `form:"end_time"`    // 结束时间，非必填
	Status     string `form:"status"`
}
