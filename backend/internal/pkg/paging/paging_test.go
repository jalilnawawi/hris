package paging

import (
	"net/url"
	"testing"
)

func TestParse(t *testing.T) {
	cases := []struct {
		query     string
		want      Params
		errFields map[string]string
	}{
		{"", Params{1, 10}, map[string]string{}},
		{"page=3&perPage=25", Params{3, 25}, map[string]string{}},
		{"page=0&perPage=abc", Params{1, 10}, map[string]string{"page": "harus integer positif", "perPage": "harus integer positif"}},
		{"perPage=101", Params{1, 10}, map[string]string{"perPage": "maksimal 100"}},
	}
	for _, c := range cases {
		q, _ := url.ParseQuery(c.query)
		errs := map[string]string{}
		got := Parse(q, errs)
		if got != c.want {
			t.Errorf("%q: got %+v, want %+v", c.query, got, c.want)
		}
		if len(errs) != len(c.errFields) {
			t.Errorf("%q: errs %v, want %v", c.query, errs, c.errFields)
		}
		for k, v := range c.errFields {
			if errs[k] != v {
				t.Errorf("%q: errs[%s] = %q, want %q", c.query, k, errs[k], v)
			}
		}
	}
	if off := (Params{Page: 3, PerPage: 10}).Offset(); off != 20 {
		t.Errorf("Offset = %d, want 20", off)
	}
}
