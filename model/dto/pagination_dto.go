package dto

type QueryParams struct {
	Query string
	Order string
	Sort string
}

func (qp *QueryParams) IsSortValid() bool {
	return qp.Sort == "asc" || qp.Sort == "desc"
}

// di controller
type PaginationParam struct {
	Page int
	Limit int
	Offset int
}
// memberikan request ke query
type PaginationQuery struct {
	Page int
	Take int
	Skip int
}

// hasilnya
type Paging struct {
	Page int
	RowsPerPage int
	TotalRows int
	TotalPages int
}