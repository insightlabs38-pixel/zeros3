package main

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"math"
	"net/http/httptest"
	"slices"
	"testing"
	"time"
)

func lr12All(t *testing.T, mode int, rows []lr12Row, basis *lr12Index) int {
	t.Helper()
	sum := 0
	for off := 0; off < len(rows); off += maxSyncBatchDescriptors {
		sum += len(lr12EncodeOK(t, mode, rows[off:min(off+maxSyncBatchDescriptors, len(rows))], basis))
	}
	return sum
}

func TestLR12FollowupContexts(t *testing.T) {
	families := [][3]string{{"go", "go-0", "go-1"}, {"kubernetes", "kube-0", "kube-1"}, {"cpython", "python-0", "python-1"}}
	for _, fam := range families {
		t.Run(fam[0], func(t *testing.T) {
			env := lr12Setup(t, fam[1], fam[2])
			r1 := env.target
			r2 := lr12Roster(t, fam[1][:len(fam[1])-1]+"2", nil)
			rev1 := lr12MakeIndex(r1)
			bootstrap := lr12All(t, lr12Raw, env.basis.rows, nil)
			raw1 := lr12All(t, lr12Raw, r1, nil)
			raw2 := lr12All(t, lr12Raw, r2, nil)
			b1 := lr12All(t, lr12Basis, r1, env.basis)
			b2old := lr12All(t, lr12Basis, r2, env.basis)
			b2new := lr12All(t, lr12Basis, r2, rev1)
			fmt.Printf("ROLLOVER,%s,%d,%d,%d,%d,%d,%d,%d\n", fam[0], len(r1), len(r2), bootstrap, raw1, raw2, b1, b2old)
			fmt.Printf("REFRESH,%s,%d,%d,%d,%d\n", fam[0], b2new, bootstrap+b1+b2new, b1+b2new, raw1+raw2)
			rows := r1[:min(1024, len(r1))]
			raw := lr12EncodeOK(t, lr12Raw, rows, nil)
			reference, _ := env.post(t, raw, 200)
			clone := *env // independent server/basis while sharing only actual CAS
			srv := NewServer(env.store, env.client.Creds, env.client.Region)
			srv.lr12Basis = rev1
			ts := httptest.NewServer(srv)
			defer ts.Close()
			clone.client.Endpoint, clone.client.HTTPClient = ts.URL, ts.Client()
			// Sender's stale roster is genuinely useful and encodes small;
			// receiver's independently advanced roster still rejects its ID.
			stale := lr12EncodeOK(t, lr12Basis, rows, env.basis)
			fallback, dt := clone.post(t, stale, 409)
			back, rt := clone.post(t, raw, 200)
			if !bytes.Equal(reference, back) {
				t.Fatal("stale signed context fallback changed native answer")
			}
			// A shared basis encodes the source roster, including rows that
			// the destination CAS still does not hold. Membership is NOT implied.
			using := lr12EncodeOK(t, lr12Basis, rows, rev1)
			reused, _ := clone.post(t, using, 200)
			if !bytes.Equal(reference, reused) {
				t.Fatal("cached basis was incorrectly treated as CAS presence")
			}
			fmt.Printf("STALE,%s,%d,%d,%d,%d,%d,%d,%d,%d\n", fam[0], len(rows), len(stale), len(fallback), len(raw), len(back), len(using), dt.Nanoseconds(), rt.Nanoseconds())
		})
	}
}

func TestLR12FollowupCompression(t *testing.T) {
	for _, n := range []string{"go-1", "kube-1", "python-1"} {
		rows := lr12Roster(t, n, nil)
		for _, width := range []int{256, 1024} {
			p := rows[:min(width, len(rows))]
			json := lr12EncodeOK(t, lr12JSON, p, nil)
			raw := lr12EncodeOK(t, lr12Raw, p, nil)
			// The independent-full-digest floor assumes no retained
			// dictionary, exact order, and no repeat digests in the fixture.
			floor := 32 * len(p)
			freq := map[uint32]int{}
			for _, row := range p {
				freq[row.n]++
			}
			ent := 0.0
			for _, c := range freq {
				v := float64(c) / float64(len(p))
				ent -= v * math.Log2(v)
			}
			for _, level := range []int{1, 6, 9} {
				var out bytes.Buffer
				z, e := gzip.NewWriterLevel(&out, level)
				if e != nil {
					t.Fatal(e)
				}
				var times [16]int64
				var before []byte
				for i := range times {
					start := time.Now()
					out.Reset()
					out.WriteString("ZR12")
					out.WriteByte(lr12Gzip)
					z.Reset(&out)
					if _, e := z.Write(json); e != nil {
						t.Fatal(e)
					}
					if e := z.Close(); e != nil {
						t.Fatal(e)
					}
					times[i] = time.Since(start).Nanoseconds()
					if i == 0 {
						before = bytes.Clone(out.Bytes())
					}
					if !bytes.Equal(before, out.Bytes()) {
						t.Fatal("compression lacks stable wire")
					}
					v, e := lr12Decode(out.Bytes(), nil)
					if e != nil || !slices.Equal(p, v) {
						t.Fatal("stronger gzip lost ordered full rows", e)
					}
				}
				slices.Sort(times[:])
				fmt.Printf("ZIP,%s,%d,%d,%d,%d,%d,%d,%d,%.5f\n", n, width, level, len(p), floor, len(raw), len(out.Bytes()), (times[7]+times[8])/2, ent)
			}
		}
	}
}
