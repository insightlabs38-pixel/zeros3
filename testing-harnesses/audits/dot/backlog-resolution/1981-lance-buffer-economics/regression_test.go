package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestBacklogReferenceLanceBufferEconomics1981(t *testing.T) {
	type col struct {
		ColumnBuffers [][2]int `json:"column_buffers"`
		Pages         [][][2]int
	}
	type item struct {
		Name, Group, SHA256 string
		Bytes, Rows         int
		ColumnsNames        []string `json:"columns_names"`
		Physical            struct {
			Ranges        [][2]int
			MetaStart     int `json:"meta_start"`
			Columns       []col
			GlobalBuffers [][2]int `json:"global_buffers"`
		}
	}
	d := "/tmp/zs-resume/studies/1980"
	raw, e := os.ReadFile(filepath.Join(d, "geometry.json"))
	if e != nil {
		t.Fatal(e)
	}
	var rows []item
	if e = json.Unmarshal(raw, &rows); e != nil {
		t.Fatal(e)
	}
	type part struct {
		o, n int
		sum  [32]byte
	}
	type result struct {
		pieces            []part
		price             map[[32]byte]int64
		logical           map[[32]byte]int64
		recipe            int64
		touch             int64
		selected          int64
		name, group, mode string
	}
	priceMemo := map[[32]byte]int64{}
	var all []result
	for _, r := range rows {
		b, e := os.ReadFile(filepath.Join(d, "data", r.Name+".lance"))
		if e != nil {
			t.Fatal(e)
		}
		if len(b) != r.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != r.SHA256 {
			t.Fatal("actual source")
		}
		// Exact physical intervals for complete id+size projection, plus all footer and global buffers. No decoded-row or remote throughput claim.
		needed := [][2]int{{r.Physical.MetaStart, len(b) - r.Physical.MetaStart}}
		needed = append(needed, r.Physical.GlobalBuffers...)
		for j, n := range r.ColumnsNames {
			if n == "id" || n == "size" {
				c := r.Physical.Columns[j]
				needed = append(needed, c.ColumnBuffers...)
				for _, p := range c.Pages {
					needed = append(needed, p...)
				}
			}
		}
		for _, threshold := range []int{-1, 0, 4096, 16384, 65536} {
			mode := fmt.Sprint(threshold)
			if threshold == -1 {
				mode = "stock"
			}
			bounds := []int{0, len(b)}
			if threshold >= 0 {
				for _, x := range r.Physical.Ranges {
					if x[1] >= threshold {
						bounds = append(bounds, x[0], x[0]+x[1])
					}
				}
				bounds = append(bounds, r.Physical.MetaStart)
			}
			slices.Sort(bounds)
			bounds = slices.Compact(bounds)
			q := result{price: map[[32]byte]int64{}, logical: map[[32]byte]int64{}, name: r.Name, group: r.Group, mode: mode}
			content := map[[32]byte][]byte{}
			var recipe []byte
			recipe = binary.AppendUvarint(recipe, uint64(len(b)))
			for i := 1; i < len(bounds); i++ {
				for at, end := bounds[i-1], bounds[i]; at < end; {
					n := findCDCBoundary(b[at:end])
					if n <= 0 || n > end-at {
						t.Fatal("CDC geometry")
					}
					data := b[at : at+n]
					sha := sha256.Sum256(data)
					if prev, yes := content[sha]; yes && !bytes.Equal(prev, data) {
						t.Fatal("content identity")
					}
					content[sha] = data
					cost, yes := priceMemo[sha]
					if !yes {
						cost = packPriceLen(data) + packRecordBytes
						priceMemo[sha] = cost
					}
					q.pieces = append(q.pieces, part{at, n, sha})
					q.price[sha] = cost
					q.logical[sha] = int64(n)
					recipe = append(recipe, sha[:]...)
					recipe = binary.AppendUvarint(recipe, uint64(n))
					at += n
				}
			}
			q.recipe = int64(len(recipe))
			// Reconstruct exactly from the actual selected source chunk map and ordered recipe.
			var out []byte
			for _, p := range q.pieces {
				out = append(out, content[p.sum]...)
			}
			if !bytes.Equal(out, b) {
				t.Fatal("whole native-boundary reference identity")
			}
			for _, p := range q.pieces {
				for _, v := range needed {
					if v[1] > 0 && p.o < v[0]+v[1] && v[0] < p.o+p.n {
						q.touch += int64(p.n)
						break
					}
				}
			}
			for _, v := range needed {
				q.selected += int64(v[1])
			}
			all = append(all, q)
		}
	}
	for _, group := range []string{"actual-major", "actual-near"} {
		for _, mode := range []string{"stock", "0", "4096", "16384", "65536"} {
			p, l := map[[32]byte]int64{}, map[[32]byte]int64{}
			var rec, solo, touch, need, pieces int64
			files := 0
			for _, q := range all {
				if q.group != group || q.mode != mode {
					continue
				}
				files++
				maps.Copy(p, q.price)
				maps.Copy(l, q.logical)
				rec += q.recipe
				pieces += int64(len(q.pieces))
				touch += q.touch
				need += q.selected
				for _, v := range q.price {
					solo += v
				}
			}
			var pack, logical int64
			for _, v := range p {
				pack += v
			}
			for _, v := range l {
				logical += v
			}
			if files != 6 {
				t.Fatal("actual group coverage")
			}
			t.Logf("group=%s mode=%s files=%d pieces=%d distinct=%d logicalBytes=%d packedModel=%d explicitRecipe=%d packedPlusRecipe=%d individualPackModel=%d completeProjectionTouched=%d actualNeeded=%d", group, mode, files, pieces, len(p), logical, pack, rec, pack+rec, solo, touch, need)
		}
	}
	if len(all) != 60 {
		t.Fatal("study coverage", len(all))
	}
}
