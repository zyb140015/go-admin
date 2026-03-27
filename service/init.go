package service

import "go-admin/define"


func NewQueryRequest() *QueryRequest{
	return &QueryRequest{
		Page: define.DefaultPage,
		PageSize: define.DefaultPageSize,
		Keyword: "",
	}
}