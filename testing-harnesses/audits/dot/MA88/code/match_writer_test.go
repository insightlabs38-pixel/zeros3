package main

import "testing"

func TestMA88MatchWriter(t *testing.T) {
	for _, c := range []struct {
		p     []string
		n     int
		match bool
	}{
		{[]string{"", "a", "b", "c"}, 3, true},
		{[]string{"abc", "d"}, 3, false},
		{[]string{"abcd", "abc"}, 3, false},
		{[]string{"abb"}, 3, false},
		{[]string{"a"}, 1, false},
	} {
		w := repPQMatchWriter{want: []byte("abc")}
		for _, p := range c.p {
			if n, e := w.Write([]byte(p)); e != nil || n != len(p) {
				t.Fatal("writer contract", n, e)
			}
		}
		g := !w.mismatch && w.n == len(w.want)
		if w.n != c.n || g != c.match {
			t.Fatalf("%+v vs %+v", c, w)
		}
	}
}
