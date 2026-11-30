package paging

import (
	"net/url"
	"strconv"
)

const (
	DefaultPerPage = 10
	MaxPerPage     = 100
)

type Params struct {
	Page    int
	PerPage int
}

func (p Params) Offset() int { return (p.Page - 1) * p.PerPage }

// Parse membaca query `page` dan `perPage`. Error validasi ditulis ke errs (key = nama param),
// supaya bisa digabung dengan error filter lain sebelum dikirim sebagai 422.
func Parse(q url.Values, errs map[string]string) Params {
	p := Params{Page: 1, PerPage: DefaultPerPage}
	if v := q.Get("page"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 {
			errs["page"] = "harus integer positif"
		} else {
			p.Page = n
		}
	}
	if v := q.Get("perPage"); v != "" {
		n, err := strconv.Atoi(v)
		switch {
		case err != nil || n < 1:
			errs["perPage"] = "harus integer positif"
		case n > MaxPerPage:
			errs["perPage"] = "maksimal 100"
		default:
			p.PerPage = n
		}
	}
	return p
}
