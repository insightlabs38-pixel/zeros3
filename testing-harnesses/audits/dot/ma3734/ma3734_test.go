package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestMA3734Corpus(t *testing.T) {
	for _, family := range []string{"pydantic-core", "sqlglot"} {
		t.Run(family, func(t *testing.T) {
			raw, e := os.ReadFile(filepath.Join("..", "..", "lr934", "fixtures", family+".whl"))
			mustOK(t, e)
			l := newAuthLab(t)
			env, c, _, done := f34ZipCall(t, l, "archive", raw)
			defer done()
			segs, e := zipParse(c)
			mustOK(t, e)
			k := -1
			for i, s := range segs {
				if len(s.units) > 1 && len(s.index) > 0 && (k < 0 || s.outLen > segs[k].outLen) {
					k = i
				}
			}
			if k < 0 {
				t.Fatal("real wheel had no multi-unit predictive entry")
			}
			q := segs[k]
			a, n := q.out+q.outLen/4, min(4096, q.outLen/4)
			env.Cache = newRepReadCache(32 << 20)
			var pick zipColdSelection
			_, e = zipParseCapture(c, a, a+n, &pick)
			mustOK(t, e)
			fresh, e := repIRParseSkeleton(q.skel, int(max(q.plainLen, 1)))
			mustOK(t, e)
			if pick.k != k || !reflect.DeepEqual(pick.sk, fresh) {
				t.Fatal("cold checked skeleton differs from independently parsed one")
			}
			var warm zipColdSelection
			_, e = zipParseCapture(c, a, a+n, &warm)
			mustOK(t, e)
			if warm.sk != nil {
				t.Fatal("table hit should not retain a cold pointer")
			}
			for _, q := range [][2]int64{{a, n}, {0, 36}, {a + 17, min(n, 31)}} {
				env.Cache = newRepReadCache(32 << 20)
				f34Range(t, c, raw, q[0], q[1])
			}
			t.Log("MA3734 exact: cold capture equals fresh parse, warm none, source clips unchanged")
		})
	}
}
func TestMA3734Signed(t *testing.T) {
	l := newAuthLab(t)
	tree := b8Tree(7, 18)
	raw := b8Zip(t, tree)
	l.put("rel/a.zip", raw)
	l.put("rel/a.tar", b8Tar(t, tree, 1700000000))
	l.put("rel/b.zip", b8Zip(t, b8Edit(b8Tree(7, 18), 3)))
	p := OptimizePolicy{}
	p.noLZRCFrames = true
	if b8Optimize(t, l, p).Failed != 0 {
		t.Fatal("optimizer did not publish fixture")
	}
	forms := b8Forms(t, l)
	var key string
	var form *authRecord
	for _, name := range []string{"rel/a.zip", "rel/b.zip"} {
		f := forms[name]
		if f == nil || f.Root == nil || f.Form != authFormRep {
			continue
		}
		w, e := l.s.repRootReplay(f.Root)
		mustOK(t, e)
		if w.zipSeek {
			key, form = name, f
			break
		}
	}
	if form == nil {
		t.Fatal("fixture did not publish an authoritative indexed ZIP")
	}
	raw = l.want[key]
	creds := Credentials{AccessKeyID: "AKIATESTACCESSKEY0001", SecretAccessKey: "TestSecretKeyForZeroS3UnitTests0123456789"}
	ts := httptest.NewServer(NewServer(l.s, creds, "us-east-1"))
	defer ts.Close()
	sign := testSigner{accessKey: creds.AccessKeyID, secretKey: creds.SecretAccessKey, region: "us-east-1"}
	before, fall := l.s.auth.rangeReads.Load(), l.s.auth.fallbacks.Load()
	for _, a := range []int{0, 47, 256, 3807, len(raw) / 2, len(raw) - 4096} {
		size := min(4096, len(raw)-a)
		if size <= 0 {
			t.Fatal("fixture range missing")
		}
		l.s.repCache().purge()
		h := mustSignedRequest(t, sign, http.MethodGet, ts.URL+"/b/"+key, nil)
		h.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", a, a+size-1))
		res, e := ts.Client().Do(h)
		mustOK(t, e)
		got, e := io.ReadAll(res.Body)
		mustOK(t, e)
		mustOK(t, res.Body.Close())
		if res.StatusCode != http.StatusPartialContent || !bytes.Equal(got, raw[a:a+size]) {
			t.Fatal("authority signed ZIP bytes changed")
		}
	}
	if l.s.auth.rangeReads.Load()-before != 6 || l.s.auth.fallbacks.Load() != fall {
		t.Fatal("did not isolate signed authority route")
	}
	t.Log("MA3734 exact: cold-cache signed indexed ZIP ranges")
}
