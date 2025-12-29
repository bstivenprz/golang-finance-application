package utils

type PaginationQuery struct {
	Page int `form:"page" binding:"required,min=1"`
}
