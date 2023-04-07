package common

import (
	"math"
	"os"
	"strconv"

	"github.com/indirapravianti/model/dto"
)

// validasi
func GetPaginationParams(params dto.PaginationParam) dto.PaginationQuery {
	var page int
	var take int
	var skip int

	if params.Page > 0 {
		page = params.Page
	} else {
		page = 1
	}

	if params.Limit == 0 {
		LoadFileEnv(".env")
		n, _ := strconv.Atoi(os.Getenv("DEFAULT_ROWS_PER_PAGE"))
		take = n
	} else {
		take = params.Limit
	}

	if page > 0 {
		skip = (page - 1) * take
	} else {
		skip = 0
	}

	// take -> limit, skip -> offset
	//order by itu pilihannya kolom, kalo sort itu cuma bisa asc atau desc
	return dto.PaginationQuery{
		Page: page,
		Take: take,
		Skip: skip,
	}
}

func Paginate(page, limit, totalRows int) dto.Paging {
	return dto.Paging{
		Page:        page,
		TotalPages:  int(math.Ceil(float64(totalRows) / float64(limit))),
		TotalRows:   totalRows,
		RowsPerPage: limit,
	}
}
