package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"runtime"
	"testing"
)

func TestSQLite4366Members(t *testing.T) {
	for _, n := range []int{1, 64, 512, 4096} {
		src := sqlite4364Src{}
		raw := make([]byte, 4096*2)
		copy(raw, []byte("SQLite format 3\x00"))
		binary.BigEndian.PutUint16(raw[16:18], 4096)
		raw[20] = 0
		for j := 4096; j < len(raw); j++ {
			raw[j] = byte(j)
		}
		head, nodes, err := sqliteEncode(bytes.NewReader(raw), int64(len(raw)), func(d [32]byte, b []byte, _ bool) error { src[d] = bytes.Clone(b); return nil })
		if err != nil || len(nodes) != 1 {
			t.Fatal(err)
		}
		c := &repCall{Rep: &repObject{Kind: repKindSQLite, Recipe: head, Size: int64(len(raw)), Members: []repMember{{Role: repStored, SHA: nodes[0], Size: int64(len(src[nodes[0]]))}}}, env: &repEnv{Src: src}}
		for _, w := range [][2]int64{{0, 1}, {4094, 11}, {4097, 403}, {0, int64(len(raw))}} {
			a, b := new(bytes.Buffer), new(bytes.Buffer)
			e1 := sqliteReadRange(c, w[0], w[1], a)
			e2 := sqliteMemberViewRange(c, w[0], w[1], b)
			if e1 != nil || e2 != nil || !bytes.Equal(a.Bytes(), b.Bytes()) || !bytes.Equal(b.Bytes(), raw[w[0]:w[0]+w[1]]) {
				t.Fatal("range differs", w, e1, e2)
			}
		}
		capSize := int64(n) * 2 * 4096
		geom := append([]byte(sqliteRecipeTag), binary.AppendUvarint(nil, 4096)...)
		geom = binary.AppendUvarint(geom, 2)
		geom = binary.AppendUvarint(geom, uint64(capSize))
		c.Rep.Recipe = geom
		c.Rep.Size = capSize
		c.Rep.Members = make([]repMember, n)
		for i := range c.Rep.Members {
			c.Rep.Members[i] = repMember{Role: repStored, SHA: nodes[0], Size: int64(len(src[nodes[0]]))}
		}
		// The authenticated record and logical page body are unchanged; this is
		// a repeated-node model, not a claim this is a user SQLite database.
		for _, off := range []int64{0, capSize - 4096, capSize - 1} {
			a, b := new(bytes.Buffer), new(bytes.Buffer)
			x := sqliteReadRange(c, off, 1, a)
			y := sqliteMemberViewRange(c, off, 1, b)
			if x != nil || y != nil || !bytes.Equal(a.Bytes(), b.Bytes()) {
				t.Fatal("modeled range differs", n, off, x, y)
			}
		}
		for _, cold := range []bool{false, true} {
			for arm := 0; arm < 2; arm++ {
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				for i := 0; i < 64; i++ {
					if cold {
						c.declared = nil
					}
					var e error
					if arm == 0 {
						e = sqliteReadRange(c, 0, 1, io.Discard)
					} else {
						e = sqliteMemberViewRange(c, 0, 1, io.Discard)
					}
					if e != nil {
						t.Fatal(e)
					}
				}
				runtime.ReadMemStats(&b)
				t.Logf("SQLite member view nodes=%d cold=%t arm=%d alloc=%d calls=64", n, cold, arm, b.TotalAlloc-a.TotalAlloc)
			}
		}
		c.Rep.Members[n-1].Role = 0
		_, e1 := sqliteOf(c)
		_, e2 := sqliteOfMembers(c)
		if fmt.Sprint(e1) != fmt.Sprint(e2) {
			t.Fatal("role check changed", e1, e2)
		}
	}
}
