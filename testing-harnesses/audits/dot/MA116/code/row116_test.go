package main

import (
	"crypto/sha256"
	"fmt"
	"strings"
	"testing"
)

func TestMA116RowGeometry(t *testing.T) {
	for shape := 0; shape < 9; shape++ {
		c := &repCLCtx{F: &repCLFile{}, K0: 2, Auto: 12, rowIdx: map[[2]int]*repIXClassIndex{}}
		for table := range c.F.Tables {
			c.ready[table] = true
			n := 0
			switch shape {
			case 0:
			case 1:
				if table%3 == 0 {
					n = table%5 + 1
				}
			case 2:
				if table == repCLTTypeDef || table == repCLTTypeRef {
					n = 2
				}
			default:
				n = (table + shape) % 5
			}
			for row := 0; row < n; row++ {
				id := sha256.Sum256([]byte{byte(table), byte(row), byte(shape)})
				c.IDs[table] = append(c.IDs[table], id)
			}
			c.F.Tables[table].Rows = uint32(n)
		}
		aliases := map[*repIXClassIndex]bool{}
		var states int
		for set := 0; set < 256; set++ {
			for _, excl := range []int{-1, repCLTTypeDef, repCLTTypeSpec, repCLTMethodDef} {
				var handles = []int{0}
				var ids = []repIXIdentity{repCLnullID}
				for _, table := range repCLSetTables(uint8(set)) {
					if table == excl {
						continue
					}
					for i, id := range c.IDs[table] {
						handles = append(handles, table<<24|(i+1))
						ids = append(ids, id)
					}
				}
				ix := repIXNewClassIndex(handles, ids, repIXAutoK0(len(ids), c.Auto))
				got, err := c.rowIndexEx(uint8(set), excl)
				if err != nil || receipt116(t, got) != receipt116(t, ix) {
					t.Fatal(shape, set, excl, err)
				}
				warm, err := c.rowIndexEx(uint8(set), excl)
				if err != nil || warm != got {
					t.Fatal(shape, set, excl, "warm cache")
				}
				states++
				aliases[got] = true
			}
		}
		t.Logf("row116 %d %d %d", shape, states, len(aliases))
	}
}

func TestMA116RowReadiness(t *testing.T) {
	c := &repCLCtx{F: &repCLFile{}, K0: 2, rowIdx: map[[2]int]*repIXClassIndex{}}
	for i := range c.ready {
		c.ready[i] = true
	}
	tabs := repCLSetTables(repCLSetEmbType)
	if len(tabs) != 2 {
		t.Fatal(tabs)
	}
	key := uint8(tabs[0])
	if _, e := c.RowIndex(key); e != nil {
		t.Fatal(e)
	}
	c.ready[tabs[1]] = false
	_, err := c.RowIndex(repCLSetEmbType)
	if err == nil || !strings.Contains(fmt.Sprint(err), repCLTableName(tabs[1])) {
		t.Fatal("unready equivalent empty table not checked")
	}
	c.ready[tabs[1]] = true
	if _, err = c.RowIndex(repCLSetEmbType); err != nil {
		t.Fatal(err)
	}
}
