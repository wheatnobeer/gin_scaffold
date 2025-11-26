package entity

// User 用户（来自权限中台）
type User struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	Nickname string `json:"nickname"`
	Avatar   string `json:"avatar"`
	DeptID   int64  `json:"deptId"`
	Sex      int    `json:"sex"`
	Email    string `json:"email"`
	Mobile   string `json:"mobile"`
}
