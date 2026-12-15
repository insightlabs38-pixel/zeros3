package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
)

func TestMA3788QuietAndPressure(t *testing.T) {
	cache := newRepReadCache(4096)
	first, mid, fresh := &repRoot{ManifestUUID: "A"}, &repRoot{ManifestUUID: "B"}, &repRoot{ManifestUUID: "A"}
	cache.putRoot(first, 0, repFileSignature{ino: 1})
	cache.putRoot(mid, 0, repFileSignature{ino: 2})
	cache.putRoot(fresh, 0, repFileSignature{ino: 3})
	for i := 0; i < 7; i++ {
		cache.putRoot(&repRoot{ManifestUUID: fmt.Sprint(i)}, 0, repFileSignature{ino: uint64(4 + i)})
	}
	if cache.getRoot("A", repFileSignature{ino: 1}) != nil ||
		cache.getRoot("A", repFileSignature{ino: 3}) != fresh ||
		cache.getRoot("B", repFileSignature{ino: 2}) != nil {
		t.Fatal("wrong FIFO incarnation")
	}
	for _, retire := range []bool{false, true} {
		c := newRepReadCache(96 << 20)
		pk, dk := [32]byte{2}, [32]byte{3}
		rep := &repObject{}
		c.putRep(pk, rep, 32)
		c.putDerived(dk, "derived", 1024)
		for i := 0; i < 12288; i++ {
			k := i % 16
			if retire {
				k = i
				if i >= 16 {
					c.dropRoot(fmt.Sprintf("root-%04d", i-16))
				}
			}
			name := fmt.Sprintf("root-%04d", k)
			if !retire && i%3 == 0 {
				c.dropRoot(name)
			}
			c.putRoot(&repRoot{ManifestUUID: name}, 0, repFileSignature{ino: uint64(i + 1)})
		}
		if c.getRep(pk) != rep || c.getDerived(dk) != "derived" || len(c.roots) != 16 || len(c.order) > 292 || cap(c.order) > 608 {
			t.Fatalf("incorrect quiet bound, tickets=%d capacity=%d", len(c.order), cap(c.order))
		}
		if c.cost != 16*512+4*32+256+1024 {
			t.Fatal("charge differs after filtering")
		}
		c.purge()
		if len(c.order) != 0 || c.cost != 0 || c.rootTicket != 0 {
			t.Fatal("purge retained cache state")
		}
	}
	t.Log("MA3788 exact: current FIFO incarnation, quiet mixed-cache bound, and purge")
}

func TestMA3788Signed(t *testing.T) {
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
	creds := Credentials{AccessKeyID: "AKIATESTACCESSKEY0001", SecretAccessKey: "TestSecretKeyForZeroS3UnitTests0123456789"}
	ts := httptest.NewServer(NewServer(l.s, creds, "us-east-1"))
	defer ts.Close()
	sign := testSigner{accessKey: creds.AccessKeyID, secretKey: creds.SecretAccessKey, region: "us-east-1"}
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
	root := form.Root
	beforeReads := l.s.auth.rangeReads.Load()
	beforeFalls := l.s.auth.fallbacks.Load()
	for i := range 24 {
		mustOK(t, l.s.publishRepRoot(root))
		lo := i * 17
		fi, e := os.Stat(l.s.repRootPath(root.ManifestUUID))
		mustOK(t, e)
		sig := repFileSig(fi)
		cache := l.s.repCache()
		if cache.getRoot(root.ManifestUUID, sig) != nil {
			t.Fatal("publication didn't drop old cache entry")
		}
		read, e := l.s.loadRepRoot(root.ManifestUUID)
		mustOK(t, e)
		if read.Rep != root.Rep || read.ObjSHA != root.ObjSHA {
			t.Fatal("published root bytes changed")
		}
		cache.putRoot(read, fi.Size(), sig)
		if cache.getRoot(root.ManifestUUID, sig) != read {
			t.Fatal("current incarnation not cached")
		}
		h := mustSignedRequest(t, sign, http.MethodGet, ts.URL+"/b/"+key, nil)
		h.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", lo, lo+4095))
		resp, e := ts.Client().Do(h)
		mustOK(t, e)
		got, e := io.ReadAll(resp.Body)
		mustOK(t, e)
		mustOK(t, resp.Body.Close())
		if resp.StatusCode != http.StatusPartialContent || !bytes.Equal(got, raw[lo:lo+4096]) {
			t.Fatal("signed replacement bytes changed")
		}
	}
	if l.s.auth.rangeReads.Load()-beforeReads != 24 || l.s.auth.fallbacks.Load() != beforeFalls {
		t.Fatal("signed reads did not use the authority route")
	}
	t.Log("MA3788 exact: 24 durable root replacements and signed authority reads")
}

type ma3788Root struct {
	p   *repRoot
	sig repFileSignature
}

func TestMA3788Concurrent(t *testing.T) {
	const n = 32
	const rounds = 1024
	c := newRepReadCache(96 << 10)
	var state [n]atomic.Pointer[ma3788Root]
	var wrong atomic.Bool
	var hits atomic.Int64
	name := func(i int) string { return fmt.Sprintf("root-%04d", i) }
	newRoot := func(i, j int) *ma3788Root {
		return &ma3788Root{&repRoot{ManifestUUID: name(i)}, repFileSignature{ino: uint64(1 + i + n*j), mtime: int64(j)}}
	}
	for i := range state {
		q := newRoot(i, 0)
		c.putRoot(q.p, 0, q.sig)
		state[i].Store(q)
	}
	start, stop := make(chan struct{}), make(chan struct{})
	var readers, writers sync.WaitGroup
	changed, observed := make(chan struct{}), make(chan struct{})
	var once sync.Once
	for k := 0; k < 6; k++ {
		k := k
		readers.Go(func() {
			<-start
			for seq := k; ; seq++ {
				select {
				case <-changed:
					once.Do(func() {
						q := state[4].Load()
						if p := c.getRoot(q.p.ManifestUUID, q.sig); p != nil && p != q.p {
							wrong.Store(true)
						}
						close(observed)
					})
				default:
				}
				select {
				case <-stop:
					return
				default:
				}
				i := (seq*17 + (seq >> 4)) % n
				q := state[i].Load()
				if p := c.getRoot(q.p.ManifestUUID, q.sig); p != nil {
					hits.Add(1)
					if p != q.p {
						wrong.Store(true)
					}
				}
				if seq&127 == 0 {
					runtime.Gosched()
				}
			}
		})
	}
	for lane := 0; lane < 4; lane++ {
		lane := lane
		writers.Go(func() {
			<-start
			for j := 1; j <= rounds; j++ {
				i := lane + j%8*4
				q := newRoot(i, j)
				if j%3 == 0 {
					c.dropRoot(q.p.ManifestUUID)
				}
				c.putRoot(q.p, 0, q.sig)
				state[i].Store(q)
				if lane == 0 && j == 1 {
					close(changed)
					<-observed
				}
			}
		})
	}
	for lane := 0; lane < 2; lane++ {
		lane := lane
		writers.Go(func() {
			<-start
			for j := 0; j < rounds; j++ {
				key := fmt.Sprintf("pressure-%d-%03d", lane, j%112)
				c.putRoot(&repRoot{ManifestUUID: key}, 0, repFileSignature{ino: uint64(j + 1)})
				if j&7 == 0 {
					c.dropRoot(key)
				}
			}
		})
	}
	close(start)
	writers.Wait()
	close(stop)
	readers.Wait()
	if wrong.Load() || hits.Load() == 0 {
		t.Fatal("stale incarnation or inactive concurrent read control")
	}
	for i := range state {
		q := state[i].Load()
		c.putRoot(q.p, 0, q.sig)
	}
	for i := range state {
		q := state[i].Load()
		if c.getRoot(q.p.ManifestUUID, q.sig) != q.p {
			t.Fatal("latest root unavailable after quiescence")
		}
	}
	var charged int64
	activeTickets := make(map[string]int)
	for k, x := range c.roots {
		if k == "" {
			t.Fatal("root-key identity changed")
		}
		charged += x.cost
	}
	for _, k := range c.order {
		if x, ok := c.roots[k.uuid]; ok && x.ticket == binary.LittleEndian.Uint64(k.id[:8]) {
			activeTickets[k.uuid]++
		}
	}
	for k := range c.roots {
		if activeTickets[k] != 1 {
			t.Fatal("live root did not have one exact order ticket")
		}
	}
	if charged != c.cost || charged > c.max || len(c.order) > 2*len(c.roots)+256 {
		t.Fatal("accounting or bounded retired ticket witness differed")
	}
	t.Logf("MA3788 exact: %d concurrent exact hits, %d live roots, %d retained tickets", hits.Load(), len(c.roots), len(c.order))
}

func TestMA3788Contract(t *testing.T) {
	const n = 32768
	c := newRepReadCache(96 << 20)
	names := make([]string, n)
	for i := range n {
		names[i] = fmt.Sprintf("short-lived-%06d", i)
		c.putRoot(&repRoot{ManifestUUID: names[i]}, 0, repFileSignature{ino: uint64(i + 1)})
	}
	warm := cap(c.order)
	for _, name := range names[:n-16] {
		c.dropRoot(name)
	}
	if warm < n || cap(c.order) > 1500 || len(c.roots) != 16 || c.cost != 16*512 {
		t.Fatal("formerly wide FIFO did not contract")
	}
	for i := n - 16; i < n; i++ {
		if c.getRoot(names[i], repFileSignature{ino: uint64(i + 1)}) == nil {
			t.Fatal("wrong surviving root")
		}
	}
	t.Logf("MA3788 exact: wide visible backing contracted from %d to %d", warm, cap(c.order))
}

func TestMA3788OtherKindPrefix(t *testing.T) {
	const n = 32768
	const rootBytes = int64(n) * 512
	const spare = rootBytes / 16
	for _, grain := range []int{4, 512} {
		c := newRepReadCache(rootBytes + spare)
		roots := make([]*repRoot, n)
		sig := make([]repFileSignature, n)
		for i := range n {
			roots[i] = &repRoot{ManifestUUID: fmt.Sprintf("bounded-%06d", i)}
			sig[i] = repFileSignature{ino: uint64(i + 1)}
			c.putRoot(roots[i], 0, sig[i])
		}
		old := cap(c.order)
		var id [32]byte
		for i := range grain {
			binary.LittleEndian.PutUint64(id[:8], uint64(i+1))
			c.putDerived(id, 1, rootBytes/int64(grain))
		}
		want := int(spare / 512)
		if len(c.roots) != want || len(c.derived) != grain || c.cost != c.max || len(c.order) != want+grain {
			t.Fatal("other-class pressure changed accounting")
		}
		if cap(c.order) >= old/4 || c.frontDebt >= 512 && c.frontDebt > cap(c.order) {
			t.Fatal("hidden prefix still oversized")
		}
		for i, k := range c.order[:want] {
			j := n - want + i
			if k.uuid != roots[j].ManifestUUID || c.getRoot(k.uuid, sig[j]) != roots[j] {
				t.Fatal("surviving root order did not match")
			}
		}
		for i, k := range c.order[want:] {
			if !k.derived || binary.LittleEndian.Uint64(k.id[:8]) != uint64(i+1) || c.getDerived(k.id) != 1 {
				t.Fatal("derived ordering changed")
			}
		}
		c.purge()
		if c.frontDebt != 0 || c.cost != 0 || len(c.order) != 0 {
			t.Fatal("prefix accounting survived purge")
		}
	}
	t.Log("MA3788 exact: other-class pressure keeps live FIFO and clears hidden prefix")
}
