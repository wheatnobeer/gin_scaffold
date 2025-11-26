package entity

// Dept 部门（来自权限中台）
type Dept struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	ParentID int    `json:"parentId"`
}
