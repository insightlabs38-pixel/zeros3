package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type page5402 struct {
	Family                    string
	Page, Width, Offset, Size int
	SHA256                    string
	Openzl                    int
}
type stat5402 struct {
	raw, existing, oracle, ext int
	count                      int
	shapes                     map[string]int
	choices                    map[string]int
	pick, encode, trial        time.Duration
}

func TestExistingNumericShapeOracle5402(t *testing.T) {
	root := os.Getenv("ZS_ROOT5402")
	b, e := os.ReadFile(filepath.Join(root, "studies/5383/out/manifest.json"))
	if e != nil {
		t.Fatal(e)
	}
	var manifest struct {
		PayloadSHA string     `json:"payload_sha"`
		Rows       []page5402 `json:"rows"`
	}
	if e = json.Unmarshal(b, &manifest); e != nil {
		t.Fatal(e)
	}
	all, e := os.ReadFile("/tmp/zs-frontier5383/pages.bin")
	if e != nil {
		t.Fatal(e)
	}
	h := sha256.Sum256(all)
	if hex.EncodeToString(h[:]) != manifest.PayloadSHA || len(manifest.Rows) != 120 {
		t.Fatal("payload identity")
	}
	st := map[string]*stat5402{}
	var enc nxEncoder
	for _, p := range manifest.Rows {
		raw := all[p.Offset : p.Offset+p.Size]
		h := sha256.Sum256(raw)
		if hex.EncodeToString(h[:]) != p.SHA256 {
			t.Fatal("page identity")
		}
		s := st[p.Family]
		if s == nil {
			s = &stat5402{shapes: map[string]int{}, choices: map[string]int{}}
			st[p.Family] = s
		}
		s.raw += len(raw)
		s.ext += p.Openzl
		s.count++
		start := time.Now()
		stock, ok := enc.pick(raw, len(raw))
		s.pick += time.Since(start)
		best := len(raw)
		if ok {
			start = time.Now()
			z := enc.encode(nil, raw, stock)
			s.encode += time.Since(start)
			out := make([]byte, len(raw))
			if !nxDecode(out, z) || !bytes.Equal(out, raw) {
				t.Fatal("stock shape exact")
			}
			best = min(best, len(z))
			s.shapes[fmt.Sprintf("w%d-ph%d-map%d-p%d-l%d-m%d", stock.w, stock.ph, stock.mp, stock.pred, stock.l, stock.m)]++
		}
		s.existing += best
		choice := "stock"
		lags := []int{1, 2, 4}
		switch p.Family {
		case "weather-air":
			lags = append(lags, 53, 1325)
		case "mnist":
			lags = append(lags, 28, 784)
		case "sift":
			lags = append(lags, 128)
		case "weather-time":
			lags = append(lags, 2)
		}
		start = time.Now()
		for _, mp := range []int{nxInt, nxOrd} {
			if mp == nxOrd && p.Width < 4 {
				continue
			}
			for _, l := range lags {
				opts := []nxShape{{w: p.Width, g: 1, mp: mp, pred: nxNone}, {w: p.Width, g: 1, mp: mp, pred: nxLag, l: l}, {w: p.Width, g: 1, mp: mp, pred: nxCube, l: l}, {w: p.Width, g: 1, mp: mp, pred: nxGrad, l: 1, m: l}}
				if p.Family == "weather-air" {
					opts = append(opts, nxShape{w: p.Width, g: 1, mp: mp, pred: nxGrad, l: 53, m: 1325}, nxShape{w: p.Width, g: 1, mp: mp, pred: nxAvg, l: 1, m: l})
				}
				for _, sh := range opts {
					if sh.l+sh.m >= len(raw)/sh.w {
						continue
					}
					z := enc.encode(nil, raw, sh)
					out := make([]byte, len(raw))
					if !nxDecode(out, z) || !bytes.Equal(out, raw) {
						t.Fatal("forced shape exact", p.Family, p.Page, sh, len(z))
					}
					if len(z) < best {
						best = len(z)
						choice = fmt.Sprintf("w%d-map%d-p%d-l%d-m%d", sh.w, sh.mp, sh.pred, sh.l, sh.m)
					}
				}
			}
		}
		s.trial += time.Since(start)
		s.oracle += best
		s.choices[choice]++
	}
	for n, s := range st {
		t.Logf("%s pages%d raw%d incumbent%d shapeOracle%d external%d picked%s selected%s pick%s encode%s forcedTrial%s", n, s.count, s.raw, s.existing, s.oracle, s.ext, fmt.Sprint(s.shapes), fmt.Sprint(s.choices), s.pick, s.encode, s.trial)
	}
}
