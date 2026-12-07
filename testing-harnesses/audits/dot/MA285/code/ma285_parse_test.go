package main

import (
	"bufio"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestMA285InventoryGrammar(t *testing.T) {
	rng := rand.New(rand.NewPCG(285, 618))
	pathCases := []string{"", "a", "a/b", ".", "..", "a/.", "../a", "a/..", "a//b", "a/", "/a", "x\\z", "unicode-α", strings.Repeat("a", 4096), strings.Repeat("a", 4097)}
	for range 150000 {
		n := rng.IntN(96)
		b := make([]byte, n)
		for i := range b {
			b[i] = byte(rng.IntN(145))
		}
		if n > 0 && rng.IntN(3) == 0 {
			for i := range b {
				b[i] = []byte("abc12.////!-")[rng.IntN(12)]
			}
		}
		if backupPathOK285Old(string(b)) != backupPathOK(string(b)) {
			t.Fatal("path mismatch", b)
		}
	}
	for _, p := range pathCases {
		if backupPathOK285Old(p) != backupPathOK(p) {
			t.Fatal("path mismatch", p)
		}
	}
	fmtSizes := []string{"", "0", "00", "-0", "1", "+1", " 1", "01", "-1", "99.0", "18446744073709551616", strconv.FormatInt(math.MaxInt64, 10), "9223372036854775808"}
	for range 20000 {
		if rng.IntN(2) == 0 {
			fmtSizes = append(fmtSizes, strconv.FormatUint(rng.Uint64(), 10))
			continue
		}
		b := make([]byte, rng.IntN(24))
		for i := range b {
			b[i] = byte("0123456789x+ _-"[rng.IntN(15)])
		}
		fmtSizes = append(fmtSizes, string(b))
	}
	for _, s := range fmtSizes {
		old, e := strconv.ParseInt(s, 10, 64)
		want := e == nil && old >= 0 && s == strconv.FormatInt(old, 10)
		got, ok := readBackupLength285([]byte(s))
		if ok != want || ok && got != old {
			t.Fatal("size mismatch", s, got, ok, want)
		}
	}
	good := strings.Repeat("a", 64)
	for i, article := range []string{
		"", "bad\n", backupInventoryHeader + "dir 0 dirs\n" + good + " 0 dirs/key\n",
		backupInventoryHeader + good + " 9223372036854775807 a\n",
		backupInventoryHeader + good + " 9223372036854775808 a\n",
		backupInventoryHeader + good + " 01 file\n",
		backupInventoryHeader + strings.Repeat("A", 64) + " 1 file\n",
		backupInventoryHeader + "dir 1 a\n", backupInventoryHeader + "dir 0 a/\n",
		backupInventoryHeader + "dir 0 a\ndir 0 a\n",
		backupInventoryHeader + "dir 0 b\ndir 0 a\n",
		backupInventoryHeader + "dir 0 a\ndir 0 a!\ndir 0 a/b\n",
		backupInventoryHeader + good + " 0 no-newline",
		backupInventoryHeader + strings.Repeat("x", 65536) + "\n",
	} {
		file := filepath.Join(t.TempDir(), "inv")
		if e := os.WriteFile(file, []byte(article), 0600); e != nil {
			t.Fatal(e)
		}
		var a, b []backupInventoryLine
		x, xb, e := readBackupInventory285Old(file, func(l backupInventoryLine) error { a = append(a, l); return nil })
		y, yb, f := readBackupInventory(file, func(l backupInventoryLine) error { b = append(b, l); return nil })
		if x != y || xb != yb || fmt.Sprint(e) != fmt.Sprint(f) || !reflect.DeepEqual(a, b) {
			t.Fatal("file differential", i, x, y, xb, yb, e, f)
		}
	}
}

func TestMA285InventoryReadCost(t *testing.T) {
	for _, n := range []int{128, 4096, 65536} {
		for mode := range 3 {
			file := filepath.Join(t.TempDir(), "inv")
			f, e := os.Create(file)
			if e != nil {
				t.Fatal(e)
			}
			w := bufio.NewWriter(f)
			fmt.Fprint(w, backupInventoryHeader)
			for i := range n {
				path := fmt.Sprintf("k-%012d", i)
				if mode == 1 {
					path += "/" + strings.Repeat("toplevel/range/sparse/", 7) + "table"
				}
				if mode == 2 || i%16 == 0 {
					fmt.Fprintf(w, "dir 0 %s\n", path)
				} else {
					fmt.Fprintf(w, "%064x %d %s\n", i*1029+87, i*8192+6657, path)
				}
			}
			if e = w.Flush(); e != nil {
				t.Fatal(e)
			}
			if e = f.Close(); e != nil {
				t.Fatal(e)
			}
			var prior []backupInventoryLine
			want, bytes, e := readBackupInventory285Old(file, func(l backupInventoryLine) error { prior = append(prior, l); return nil })
			if e != nil || len(prior) != n {
				t.Fatal(n, mode, e)
			}
			var next []backupInventoryLine
			got, size, e := readBackupInventory(file, func(l backupInventoryLine) error { next = append(next, l); return nil })
			if e != nil || got != want || bytes != size || !reflect.DeepEqual(next, prior) {
				t.Fatal("owned rows", n, mode, e)
			}
			noOp := func(l backupInventoryLine) error { return nil }
			for r := range 7 {
				for i := range 5 {
					arm := (r + i) % 5
					fn := readBackupInventory285Old
					switch arm {
					case 1:
						fn = readBackupInventory
					case 3:
						fn = readBackupInventory285PathOnly
					case 4:
						fn = readBackupInventory285DecimalOnly
					}
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					start := time.Now()
					count := max(3, min(300, 85000/n))
					for range count {
						h, s, e := fn(file, noOp)
						if e != nil || h != want || s != bytes {
							t.Fatal("parser", h, s, e)
						}
					}
					wall := time.Since(start)
					runtime.ReadMemStats(&b)
					fmt.Printf("MA285 %d %d %d %d %d %d %d %d\n", n, mode, r, arm, count, size, b.TotalAlloc-a.TotalAlloc, wall.Nanoseconds())
				}
			}
		}
	}
}
