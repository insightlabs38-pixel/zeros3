//go:build df258ab

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"testing"
	"time"
)

// Queries of section 16zz9 over taxi trips (DF258_TRIP in DF258_STORE), in one process: this file builds on the pin, too. Prints ms: the first, then the median.
func TestDF258AB(t *testing.T) {
	s, err := OpenStoreShared(os.Getenv("DF258_STORE"))
	mustOK(t, err)
	defer s.Close()
	for _, c := range [][2]string{
		{"all rows", `"where":{"field":"fare","op":"gt","value":-100000},"aggregate":[{"op":"count"}]`},
		{"one day", `"where":{"and":[{"field":"pickup","op":"ge","value":"2024-01-17T00:00:00Z"},{"field":"pickup","op":"lt","value":"2024-01-18T00:00:00Z"}]},"aggregate":[{"op":"count"}]`},
		{"a few far", `"where":{"field":"distance","op":"gt","value":30},"select":["id","tip"]`},
		{"by key", `"where":{"and":[{"field":"id","op":"lt","value":3000},{"field":"distance","op":"gt","value":3}]},"select":["id","tip"]`},
	} {
		var l []float64
		rows := 0
		for range 9 {
			var q RecordsQuery
			mustOK(t, json.Unmarshal([]byte(`{"version":1,"index":"none","from":{"id":"`+os.Getenv("DF258_TRIP")+`"},`+c[1]+`}`), &q))
			rows = 0
			at := time.Now()
			_, err := s.RecordsQuery(t.Context(), &q, func(*QueryResult, *QueryRow) (bool, error) { rows++; return false, nil })
			mustOK(t, err)
			l = append(l, float64(time.Since(at).Microseconds())/1e3)
		}
		first := l[0]
		l = l[1:]
		slices.Sort(l)
		fmt.Printf("%-10s first %7.2f  then %7.2f  (%d rows)\n", c[0], first, l[len(l)/2], rows)
	}
}
