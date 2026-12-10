package utils

import "math"

type PaginationParam struct {
	Count int         `json:"count"`
	Page  int         `json:"page"`
	Limit int         `json:"limit"`
	Data  interface{} `json:"data"`
}

type PaginationResult struct {
	TotalPage    int         `json:"totalPage"`
	TotalData    int         `json:"totalData"`
	NextPage     *int        `json:"nextPage"`
	PreviousPage *int        `json:"previousPage"`
	Page         int         `json:"page"`
	Limit        int         `json:"limit"`
	Data         interface{} `json:"data"`
}

func GenaratePagination(param PaginationParam) PaginationResult {
	totalPage := int(math.Ceil(float64(param.Count) / float64(param.Limit)))

	var (
		nextPage     int
		previousPage int
	)

	if param.Page < totalPage {
		nextPage = param.Page + 1
	}

	if param.Page > totalPage {
		previousPage = param.Page - 1
	}

	return PaginationResult{
		TotalPage:    totalPage,
		TotalData:    param.Count,
		NextPage:     &nextPage,
		PreviousPage: &previousPage,
		Page:         param.Page,
		Limit:        param.Limit,
		Data:         param.Data,
	}
}
