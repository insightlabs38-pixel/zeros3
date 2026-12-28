package main

import (
	"encoding/json"
	"fmt"
	"math"
	"math/big"
	"math/rand"
	"strings"
	"testing"
)

func TestBacklogExactBudgetDecimal2786(t *testing.T) {
	units := map[string]int64{"": 1, "B": 1, "KB": 1000, "MB": 1000000, "GB": 1000000000, "TB": 1000000000000, "PB": 1000000000000000, "KiB": 1 << 10, "MiB": 1 << 20, "GiB": 1 << 30, "TiB": 1 << 40, "PiB": 1 << 50}
	cases := 0
	compare := func(number, unit string) {
		t.Helper()
		b, _ := json.Marshal(number + " " + unit)
		q, ok := new(big.Rat).SetString(number)
		if !ok {
			t.Fatal("bad oracle fixture")
		}
		q.Mul(q, new(big.Rat).SetInt64(units[unit]))
		integer := new(big.Int).Quo(q.Num(), q.Denom())
		var got BudgetSize
		e := json.Unmarshal(b, &got)
		if integer.IsInt64() {
			if e != nil || int64(got) != integer.Int64() {
				t.Fatal("decimal conversion differs", number, unit, got, integer, e)
			}
		} else if e == nil {
			t.Fatal("out-of-range size accepted")
		}
		cases++
	}
	// Ordinary units and fractional conversion, maximum representable whole integer.
	for _, n := range []string{"0", "0.00", "1", "1.5", "0.1", ".5", "1.", "750", "1234.56789", "999.000001", "9007199254740993", "9223372036854775807", "9223372036854775808", "0." + strings.Repeat("0", 499) + "1"} {
		for u := range units {
			compare(n, u)
		}
	}
	rng := rand.New(rand.NewSource(2786))
	keys := []string{"", "B", "KB", "MB", "GB", "TB", "PB", "KiB", "MiB", "GiB", "TiB", "PiB"}
	for i := 0; i < 5000; i++ {
		n := fmt.Sprintf("%d.%018d", rng.Int63n(1<<45), rng.Int63n(1e18))
		compare(n, keys[i%len(keys)])
	}
	for _, n := range []string{"", " ", ".", "1.2.3", "-1", "+1", "1e3", "one", "1XB", "1 Ki B", "null"} {
		b, _ := json.Marshal(n)
		var v BudgetSize
		if e := json.Unmarshal(b, &v); e == nil {
			t.Fatal("invalid unit syntax accepted", n)
		}
	}
	for _, n := range []int64{0, 1, 1 << 53, math.MaxInt64} {
		b, _ := json.Marshal(n)
		var v BudgetSize
		if e := json.Unmarshal(b, &v); e != nil || int64(v) != n {
			t.Fatal("ordinary integer", n, v, e)
		}
	}
	p, e := parseBudgetPolicy([]byte(`{"version":1,"scopes":[{"name":"fixture","members":["fixture"],"max_bytes":"1.5MiB","max_objects":17,"max_retained_bytes":"10.25MB","max_staged_bytes":"1 KiB","max_unique_bytes":"12345.67 B"}]}`))
	if e != nil {
		t.Fatal(e)
	}
	l := p.Scopes[0].limits()
	want := budgetVec{1572864, 17, 10250000, 1024, 12345}
	if l != want {
		t.Fatal("actual policy", l, want)
	}
	t.Logf("exact decimal rational oracle %d unit conversions, actual native policy all five limits, integer and invalid syntax controls", cases)
}
