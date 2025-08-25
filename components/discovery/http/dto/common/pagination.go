package common

type PaginationRequest struct {
	Limit  int `form:"limit,default=20" binding:"min=1,max=100"`
	Offset int `form:"offset,default=0" binding:"min=0"`
}

type PaginationResponse struct {
	Total   int  `json:"total"`
	Limit   int  `json:"limit"`
	Offset  int  `json:"offset"`
	HasMore bool `json:"has_more"`
}

func (p *PaginationResponse) CalculateHasMore(total, limit, offset int) {
	p.Total = total
	p.Limit = limit
	p.Offset = offset
	p.HasMore = (offset + limit) < total
}
