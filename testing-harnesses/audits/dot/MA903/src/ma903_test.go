package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
)

func TestMA903SQLitePageOneHistoryPrice(t *testing.T) {
	type set map[[32]byte]int64
	for _, name := range []string{"small-updates", "overflow-updates", "vacuum-churn"} {
		t.Run(name, func(t *testing.T) {
			files, e := filepath.Glob("../data/" + name + "/*.db")
			mustOK(t, e)
			if len(files) < 16 {
				t.Fatal("short history")
			}
			var histories [3][]set
			priceMemo := set{}
			for _, path := range files {
				original, e := os.ReadFile(path)
				mustOK(t, e)
				for arm := range 3 {
					var ix []int
					if arm == 1 {
						for _, range0 := range [][2]int{{24, 40}, {92, 100}} {
							for i := range0[0]; i < range0[1]; i++ {
								ix = append(ix, i)
							}
						}
					}
					if arm == 2 {
						for i := 18; i < 100; i++ {
							ix = append(ix, i)
						}
					}
					b := append([]byte(nil), original...)
					side := make([]byte, len(ix))
					for i, j := range ix {
						side[i] = b[j]
						b[j] = 0
					}
					src := newRepMem()
					added := set{}
					charge := func(id [32]byte, b []byte) {
						if priceMemo[id] == 0 {
							priceMemo[id] = packPriceLen(b) + packRecordBytes
						}
						added[id] = priceMemo[id]
					}
					nodeSizes := map[[32]byte]int64{}
					raw, nodes, e := sqliteEncode(bytes.NewReader(b), int64(len(b)), func(id [32]byte, b []byte, node bool) error {
						if q := src.put(b); q != id {
							t.Fatal("encoder component address differs")
						}
						charge(id, b)
						if node {
							nodeSizes[id] = int64(len(b))
						}
						return nil
					})
					mustOK(t, e)
					obj := repObject{Kind: repKindSQLite, Size: int64(len(b)), Recipe: raw}
					for _, id := range nodes {
						obj.Members = append(obj.Members, repMember{Role: repStored, SHA: id, Size: nodeSizes[id]})
					}
					native, e := obj.marshal()
					mustOK(t, e)
					nativeID := src.put(native)
					if arm == 0 {
						charge(nativeID, native)
					} else {
						// Price side bytes in one proxy envelope, not a second physical chunk.
						recovered := append([]byte{byte(arm)}, binary.AppendUvarint(nil, uint64(len(side)))...)
						recovered = append(recovered, side...)
						recovered = append(recovered, native...)
						charge(sha256.Sum256(recovered), recovered)
					}
					call, e := (&repEnv{Src: src, Limits: repProdLimits}).open(nativeID)
					mustOK(t, e)
					var out bytes.Buffer
					call.W = &out
					mustOK(t, (repSQLiteDecoder{}).Decode(call))
					decoded := out.Bytes()
					if len(decoded) != len(original) {
						t.Fatal("decoded length differs")
					}
					for i, j := range ix {
						decoded[j] = side[i]
					}
					if !bytes.Equal(decoded, original) {
						t.Fatal("restored original bytes differ")
					}
					histories[arm] = append(histories[arm], added)
				}
			}
			for _, window := range []int{len(files), 4, 1} {
				for arm := range 3 {
					unique := set{}
					for _, set0 := range histories[arm][len(files)-window:] {
						for d, n := range set0 {
							unique[d] = n
						}
					}
					sum := int64(0)
					for _, n := range unique {
						sum += n
					}
					t.Logf("MA903 family=%s keep=%d arm=%d objects=%d price=%d exact_snapshots=%d", name, window, arm, len(unique), sum, len(files))
				}
			}
		})
	}
}
