package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"testing"
)

type lrgitSet struct {
	chunks   map[[32]byte]int64
	envelope int64
}

func TestLRGitPathNativePrices(t *testing.T) {
	for _, fam := range []string{"curl", "nginx", "jq"} {
		t.Run(fam, func(t *testing.T) {
			prices := map[[32]byte]int64{}
			var models [2][]lrgitSet
			for version := range 3 {
				for arm, name := range []string{"ordinary", "path-walk"} {
					fixture := fmt.Sprintf("%s-%d-%s", fam, version, name)
					item := lrgitSet{chunks: map[[32]byte]int64{}}
					t.Run(fixture, func(t *testing.T) {
						data, e := os.ReadFile("../data/" + fixture + ".pack")
						mustOK(t, e)
						l := newAuthLab(t)
						l.put("sample.pack", data)
						root, _, e := l.s.repConstructAt(l.man("sample.pack"), nil, nil, 0, true)
						mustOK(t, e)
						envSrc := l.s.newRepSource(root.Descs, nil)
						defer envSrc.close()
						env := &repEnv{Src: envSrc, Limits: repProdLimits}
						c, e := env.open(root.Rep)
						mustOK(t, e)
						if c.Rep.Kind != repKindGit {
							t.Fatal("not native Git")
						}
						var got bytes.Buffer
						n, d, e := env.reconstruct(root.Rep, &got)
						mustOK(t, e)
						digest := sha256.Sum256(data)
						if n != int64(len(data)) || d != digest || !bytes.Equal(got.Bytes(), data) {
							t.Fatal("native exact Git replay differs")
						}
						closure, e := repClosureFromSource(root, envSrc)
						mustOK(t, e)
						body, e := root.marshal()
						mustOK(t, e)
						item.envelope = int64(len(body))
						for _, ch := range closure.chunks {
							var h [32]byte
							raw, e := hex.DecodeString(ch.SHA256)
							mustOK(t, e)
							if len(raw) != 32 {
								t.Fatal("invalid stored component address")
							}
							copy(h[:], raw)
							price := prices[h]
							if price == 0 {
								b, e := repReadObject(envSrc, h, ch.Length, repDirectMax)
								mustOK(t, e)
								price = packPriceLen(b) + packRecordBytes
								prices[h] = price
							}
							item.chunks[h] = price
						}
						t.Logf("LRGIT native=%s raw=%d exact=%x chunks=%d logical=%d envelope=%d", fixture, len(data), digest, len(item.chunks), len(closure.logic), item.envelope)
					})
					if len(item.chunks) == 0 {
						t.FailNow()
					}
					models[arm] = append(models[arm], item)
				}
			}
			for _, keep := range []int{1, 2, 3} {
				for arm, name := range []string{"ordinary", "path-walk"} {
					all := map[[32]byte]int64{}
					var overhead, price int64
					for _, r := range models[arm][3-keep:] {
						overhead += r.envelope
						for h, n := range r.chunks {
							all[h] = n
						}
					}
					for _, n := range all {
						price += n
					}
					t.Logf("LRGIT family=%s keep=%d arm=%s cas=%d root=%d total=%d unique=%d", fam, keep, name, price, overhead, price+overhead, len(all))
				}
			}
		})
	}
}
