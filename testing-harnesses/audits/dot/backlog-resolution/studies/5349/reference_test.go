package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type timeValue5349 struct {
	Index          int64
	RawBits        string `json:"raw_bits"`
	Model, Library []int64
	ModelError     string `json:"model_error"`
	LibraryError   string `json:"library_error"`
}
type timeCase5349 struct {
	File, Var, Units, Calendar, Dtype string
	Values                            []timeValue5349
	Exact                             int
}

func timePoint5349(n int64, s []int64) []int64 {
	a := make([]int64, len(s))
	for i := len(s) - 1; i >= 0; i-- {
		a[i], n = n%s[i], n/s[i]
	}
	return a
}
func timeAttr5349(v CDFVariable, name string) string {
	for _, a := range v.Attrs {
		if a.Name == name && a.Type == 2 {
			return string(a.Raw)
		}
	}
	return ""
}
func equal5349(a [7]int64, b []int64) bool {
	if len(b) != 7 {
		return false
	}
	for i, x := range a {
		if x != b[i] {
			return false
		}
	}
	return true
}
func TestClassicCalendarReference5349(t *testing.T) {
	root := os.Getenv("ZS_CDF_ROOT5293")
	b, e := os.ReadFile(filepath.Join(root, "studies/5348/out/time-oracle.json"))
	if e != nil {
		t.Fatal(e)
	}
	var cases []timeCase5349
	if e = json.Unmarshal(b, &cases); e != nil {
		t.Fatal(e)
	}
	exact, refused, libraryExact, libDifference := 0, 0, 0, 0
	for _, c := range cases {
		p := filepath.Join("/tmp/zs-netcdf5292-originals", c.File)
		if _, e = os.Stat(p); os.IsNotExist(e) {
			p = filepath.Join("/tmp/zs-time5348", c.File)
		}
		f, e := os.Open(p)
		if e != nil {
			t.Fatal(e)
		}
		st, e := f.Stat()
		if e != nil {
			t.Fatal(e)
		}
		m, e := ParseClassicCDF(f, st.Size(), 32<<20)
		if e != nil {
			t.Fatal(c.File, e)
		}
		var v CDFVariable
		found := false
		for _, x := range m.Variables {
			if x.Name == c.Var {
				v = x
				found = true
				break
			}
		}
		if !found || timeAttr5349(v, "units") != c.Units {
			t.Fatal("actual attribute", c.File, c.Var)
		}
		cal := timeAttr5349(v, "calendar")
		if cal == "" {
			cal = "standard"
		}
		if !strings.EqualFold(cal, c.Calendar) {
			t.Fatal("calendar attr", cal, c.Calendar)
		}
		plan, planErr := parse5349(c.Units, cal)
		for _, x := range c.Values {
			raw, e := ReadCDFPoint(f, st.Size(), m.Version, v, timePoint5349(x.Index, v.Shape))
			if e != nil || fmt.Sprintf("%x", raw) != x.RawBits {
				t.Fatal("actual raw coordinate", c.File, c.Var, x.Index, e)
			}
			var got [7]int64
			err := planErr
			if err == nil {
				got, err = plan.date(read5347(v.Type, raw))
			}
			if x.ModelError != "" {
				if err == nil {
					t.Fatal("held invalid coordinate admitted", c.File, c.Var, x.Index, x.ModelError, got)
				}
				refused++
				continue
			}
			if err != nil || !equal5349(got, x.Model) {
				t.Fatal("exact model date", c.File, c.Var, x.Index, got, x.Model, err)
			}
			exact++
			if equal5349(got, x.Library) {
				libraryExact++
			} else {
				if c.Var != "fraction" || x.Index != 3 && x.Index != 4 {
					t.Fatal("unexpected cftime difference", c.File, c.Var, x.Index, got, x.Library)
				}
				libDifference++
			}
		}
		f.Close()
	}
	if len(cases) != 33 || exact+refused != 3077 || libraryExact != 3060 || libDifference != 2 || refused != 15 {
		t.Fatal("coverage", len(cases), exact, refused, libraryExact, libDifference)
	}
	t.Logf("actual calendar label cases %d, admitted %d, refused %d, exact independent model %d, cftime corroborated %d, documented fractional differences %d", len(cases), exact, refused, exact, libraryExact, libDifference)
}
