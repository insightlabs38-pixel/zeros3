package main

// Volumes over NBD (DF160, section 16z3). The client here is written from the protocol document and uses its numbers,
// not the server's constants. Real clients (libnbd, qemu, fio) are in testing-harnesses/deep-frontier/DF160/code.

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

var df160BE = binary.BigEndian

// df160Client is one connection. Its methods fail the test on anything the protocol does not allow.
type df160Client struct {
	t          *testing.T
	c          net.Conn
	structured bool
	size       uint64
	flags      uint16
	cookie     uint64
}

type df160Rep struct {
	typ  uint32
	data []byte
}

func df160Dial(t *testing.T, sock string) *df160Client {
	t.Helper()
	c, err := net.Dial("unix", sock)
	mustOK(t, err)
	t.Cleanup(func() { c.Close() })
	c.SetDeadline(time.Now().Add(time.Minute))
	k := &df160Client{t: t, c: c}
	if h := k.read(18); string(h[:16]) != "NBDMAGICIHAVEOPT" || h[17] != 3 {
		t.Fatalf("greeting %q", h)
	}
	k.write([]byte{0, 0, 0, 3})
	return k
}

func (k *df160Client) read(n int) []byte {
	k.t.Helper()
	b := make([]byte, n)
	if _, err := io.ReadFull(k.c, b); err != nil {
		k.t.Fatalf("reading %d bytes: %v", n, err)
	}
	return b
}

func (k *df160Client) write(b []byte) {
	k.t.Helper()
	if _, err := k.c.Write(b); err != nil {
		k.t.Fatal(err)
	}
}

// eof checks that the server ended the connection.
func (k *df160Client) eof() {
	k.t.Helper()
	if n, err := k.c.Read(make([]byte, 1)); n != 0 || err == nil || errors.Is(err, os.ErrDeadlineExceeded) {
		k.t.Fatalf("the connection is still open: %d %v", n, err)
	}
}

func (k *df160Client) sendOpt(opt uint32, data []byte) {
	k.t.Helper()
	b := append([]byte("IHAVEOPT"), 0, 0, 0, byte(opt))
	k.write(append(df160BE.AppendUint32(b, uint32(len(data))), data...))
}

// opt sends an option and returns the replies, the final one last.
func (k *df160Client) opt(opt uint32, data []byte) (all []df160Rep) {
	k.t.Helper()
	k.sendOpt(opt, data)
	for {
		h := k.read(20)
		if df160BE.Uint64(h) != 0x3e889045565a9 || df160BE.Uint32(h[8:]) != opt {
			k.t.Fatalf("option reply %x", h)
		}
		r := df160Rep{typ: df160BE.Uint32(h[12:]), data: k.read(int(df160BE.Uint32(h[16:])))}
		if all = append(all, r); r.typ == 1 || r.typ>>31 == 1 {
			return all
		}
	}
}

func (k *df160Client) want(typ uint32, opt uint32, data []byte) []df160Rep {
	k.t.Helper()
	all := k.opt(opt, data)
	if got := all[len(all)-1]; got.typ != typ {
		k.t.Fatalf("option %d: %#x %q, want %#x", opt, got.typ, got.data, typ)
	}
	return all
}

func df160Str(s string) []byte { return append(df160BE.AppendUint32(nil, uint32(len(s))), s...) }

func df160Go(name string, infos ...uint16) []byte {
	b := df160BE.AppendUint16(df160Str(name), uint16(len(infos)))
	for _, i := range infos {
		b = df160BE.AppendUint16(b, i)
	}
	return b
}

func df160Meta(name string, q ...string) []byte {
	b := df160BE.AppendUint32(df160Str(name), uint32(len(q)))
	for _, s := range q {
		b = append(b, df160Str(s)...)
	}
	return b
}

const (
	df160Unsup, df160Invalid, df160Unknown, df160Policy, df160TooBig = 1<<31 + 1, 1<<31 + 3, 1<<31 + 6, 1<<31 + 2, 1<<31 + 9
)

// open enters transmission; structured also selects base:allocation.
func (k *df160Client) open(name string, structured bool) *df160Client {
	k.t.Helper()
	if structured {
		k.want(1, 8, nil)
		k.structured = true
		if r := k.want(1, 10, df160Meta(name, "base:allocation")); len(r) != 2 || r[0].typ != 4 || string(r[0].data[4:]) != "base:allocation" {
			k.t.Fatalf("meta context: %v", r)
		}
	}
	k.export(k.want(1, 7, df160Go(name)))
	return k
}

func (k *df160Client) export(all []df160Rep) {
	k.t.Helper()
	for _, r := range all {
		if r.typ == 3 && df160BE.Uint16(r.data) == 0 && len(r.data) == 12 {
			k.size, k.flags = df160BE.Uint64(r.data[2:]), df160BE.Uint16(r.data[10:])
			return
		}
	}
	k.t.Fatalf("no export information: %v", all)
}

const (
	df160Read, df160Write, df160Disc, df160Flush, df160Trim, df160Zero, df160Status = 0, 1, 2, 3, 4, 6, 7
)

func (k *df160Client) send(flags, typ uint16, off uint64, n uint32, payload []byte) uint64 {
	k.t.Helper()
	k.cookie++
	b := df160BE.AppendUint16(df160BE.AppendUint16([]byte{0x25, 0x60, 0x95, 0x13}, flags), typ)
	b = df160BE.AppendUint64(df160BE.AppendUint64(b, k.cookie<<32|7), off)
	k.write(append(df160BE.AppendUint32(b, n), payload...))
	return k.cookie<<32 | 7
}

type df160Reply struct {
	errno  uint32
	data   []byte
	status [][2]uint32
	chunks int
	holes  int
}

// recv reads the one reply that is outstanding, for a request at off of n bytes.
func (k *df160Client) recv(typ uint16, off uint64, n uint32, cookie uint64) (r df160Reply) {
	k.t.Helper()
	if typ == df160Read {
		r.data = bytes.Repeat([]byte{0xEE}, int(n))
	}
	covered := 0
	for {
		h := k.read(4)
		if df160BE.Uint32(h) == 0x67446698 {
			if k.structured && typ == df160Read || r.chunks > 0 {
				k.t.Fatal("a simple reply where a structured one is due")
			}
			h = k.read(12)
			if r.errno = df160BE.Uint32(h); df160BE.Uint64(h[4:]) != cookie {
				k.t.Fatalf("cookie %x", h)
			}
			if typ == df160Read && r.errno == 0 {
				r.data = k.read(int(n))
			}
			return r
		}
		if df160BE.Uint32(h) != 0x668e33ef || !k.structured {
			k.t.Fatalf("reply magic %x", h)
		}
		h = k.read(16)
		p := k.read(int(df160BE.Uint32(h[12:])))
		if df160BE.Uint64(h[4:]) != cookie {
			k.t.Fatalf("cookie %x", h)
		}
		r.chunks++
		switch kind := df160BE.Uint16(h[2:]); kind {
		case 0:
			if len(p) != 0 || h[1] != 1 {
				k.t.Fatal("malformed final chunk")
			}
		case 1, 2:
			at, m := df160BE.Uint64(p), len(p)-8
			if kind == 2 {
				m = int(df160BE.Uint32(p[8:]))
				r.holes++
			}
			if typ != df160Read || m <= 0 || at < off || at+uint64(m) > off+uint64(n) {
				k.t.Fatalf("chunk %d at %d of %d bytes", kind, at, m)
			}
			dst := r.data[at-off:][:m]
			if clear(dst); kind == 1 {
				copy(dst, p[8:])
			}
			covered += m
		case 5:
			if typ != df160Status || df160BE.Uint32(p) == 0 {
				k.t.Fatal("unexpected status chunk")
			}
			for p = p[4:]; len(p) > 0; p = p[8:] {
				r.status = append(r.status, [2]uint32{df160BE.Uint32(p), df160BE.Uint32(p[4:])})
			}
		case 1<<15 + 1:
			if r.errno = df160BE.Uint32(p); r.errno == 0 || int(df160BE.Uint16(p[4:])) != len(p)-6 {
				k.t.Fatalf("malformed error chunk %x", p)
			}
		default:
			k.t.Fatalf("chunk type %d", kind)
		}
		if h[1] == 1 {
			if typ == df160Read && r.errno == 0 && covered != int(n) {
				k.t.Fatalf("a read of %d bytes was answered with %d", n, covered)
			}
			return r
		}
	}
}

func (k *df160Client) do(flags, typ uint16, off uint64, n uint32, payload []byte) df160Reply {
	k.t.Helper()
	return k.recv(typ, off, n, k.send(flags, typ, off, n, payload))
}

func (k *df160Client) ok(flags, typ uint16, off uint64, n uint32, payload []byte) df160Reply {
	k.t.Helper()
	r := k.do(flags, typ, off, n, payload)
	if r.errno != 0 {
		k.t.Fatalf("request %d of %d bytes at %d: error %d", typ, n, off, r.errno)
	}
	return r
}

func (k *df160Client) refused(want uint32, flags, typ uint16, off uint64, n uint32, payload []byte) {
	k.t.Helper()
	if r := k.do(flags, typ, off, n, payload); r.errno != want {
		k.t.Fatalf("request %d flags %d of %d bytes at %d: error %d, want %d", typ, flags, n, off, r.errno, want)
	}
}

// close disconnects in order and waits until the server is done with the connection.
func (k *df160Client) close() {
	k.t.Helper()
	k.send(0, df160Disc, 0, 0, nil)
	k.eof()
}

func df160Serve(t *testing.T, back nbdBackend, write bool, only ...string) (sock string, n *nbdServer, stop func(context.Context)) {
	t.Helper()
	sock = filepath.Join(t.TempDir(), "nbd")
	n = newNBDServer(back, write, only)
	stop, err := n.start(sock)
	mustOK(t, err)
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
		defer cancel()
		stop(ctx)
	})
	return sock, n, stop
}

func df160Volume(t *testing.T, s *Store, size int64) string {
	t.Helper()
	r, err := s.VolumeCreate(size, VolumeGeometry{})
	mustOK(t, err)
	return r.Volume
}

func TestDF160Handshake(t *testing.T) {
	s := OpenStoreT(t, t.TempDir())
	defer s.Close()
	const size = 1<<20 + 700
	vol, other := df160Volume(t, s, size), df160Volume(t, s, 5000)
	sock, _, _ := df160Serve(t, nbdStore{s}, true)

	k := df160Dial(t, sock)
	k.want(df160Unsup, 5, nil)  // TLS
	k.want(df160Unsup, 11, nil) // extended headers
	k.want(df160Unsup, 99, []byte("what is this"))
	k.want(df160Invalid, 3, []byte("x"))
	k.want(df160Invalid, 8, []byte("x"))
	k.want(df160TooBig, 7, make([]byte, 70000))
	var names []string
	for _, r := range k.want(1, 3, nil) {
		if r.typ == 2 {
			names = append(names, string(r.data[4:]))
		}
	}
	if want := []string{vol, other}; !slices.Equal(slices.Sorted(slices.Values(names)), slices.Sorted(slices.Values(want))) {
		t.Fatalf("list: %v", names)
	}
	k.want(df160Invalid, 10, df160Meta(vol, "base:allocation")) // needs structured replies
	k.want(1, 8, nil)
	for _, bad := range [][]byte{nil, {0, 0, 0, 9, 'x'}, df160Go(vol)[:30], append(df160Go(vol), 0), {255, 255, 255, 255, 0, 0}} {
		k.want(df160Invalid, 7, bad)
		k.want(df160Invalid, 10, append(bytes.Clone(bad), 1, 2, 3))
	}
	for _, name := range []string{"", "nope", vol + "@", vol + "@0", vol + "@7", vol + "@-1", vol + "@1x", "../../etc", vol + "@head@1"} {
		k.want(df160Unknown, 6, df160Go(name))
		k.want(df160Unknown, 7, df160Go(name))
		k.want(df160Unknown, 10, df160Meta(name, "base:allocation"))
	}
	for _, c := range []struct {
		q    []string
		opt  uint32
		want int
	}{{nil, 9, 1}, {[]string{"base:"}, 9, 1}, {[]string{"qemu:dirty-bitmap:x", "base:allocation"}, 9, 1}, {[]string{"base:other"}, 9, 0},
		{nil, 10, 0}, {[]string{"base:"}, 10, 0}, {[]string{"x-y:z", "base:allocation", "base:allocation"}, 10, 1}} {
		if r := k.want(1, c.opt, df160Meta(vol, c.q...)); len(r)-1 != c.want {
			t.Fatalf("option %d with %q: %d contexts, want %d", c.opt, c.q, len(r)-1, c.want)
		}
	}

	// INFO says what GO will say, without taking the volume.
	const always = 1 | 1<<2 | 1<<3 | 1<<7 // flags, flush, FUA, DF
	info := k.want(1, 6, df160Go(vol, 0, 1, 2, 3, 77))
	w, err := s.VolumeOpenWriter(vol, 0)
	if err != nil {
		t.Fatalf("INFO took the volume: %v", err)
	}
	k.want(df160Policy, 7, df160Go(vol)) // busy
	mustOK(t, w.Close())
	k.export(info)
	if k.size != size || k.flags != always|1<<5|1<<6|1<<8|1<<11 {
		t.Fatalf("size %d, flags %#x", k.size, k.flags)
	}
	seen := map[uint16][]byte{}
	for _, r := range info[:len(info)-1] {
		seen[df160BE.Uint16(r.data)] = r.data[2:]
	}
	if len(seen) != 4 || string(seen[1]) != vol || !bytes.Equal(seen[3], []byte{0, 0, 0, 1, 0, 0, 16, 0, 2, 0, 0, 0}) {
		t.Fatalf("info: %v", seen)
	}
	k.want(1, 10, df160Meta(other, "base:allocation"))
	again := k.want(1, 7, df160Go(vol, 0, 1, 2, 3, 77))
	if !slices.EqualFunc(info, again, func(a, b df160Rep) bool { return a.typ == b.typ && bytes.Equal(a.data, b.data) }) {
		t.Fatalf("GO differs from INFO: %v %v", info, again)
	}
	k.structured = true
	k.refused(22, 0, df160Status, 0, 4096, nil) // the last SET_META_CONTEXT named another export
	k.close()

	// Read-only names.
	for name, flags := range map[string]uint16{vol + "@head": always&^(1<<7) | 2, vol + "@1": always&^(1<<7) | 2 | 1<<8} {
		if k = df160Dial(t, sock).open(name, false); k.flags != flags {
			t.Fatalf("%s: flags %#x, want %#x", name, k.flags, flags)
		}
		k.refused(1, 0, df160Write, 0, 3, []byte("abc"))
		k.refused(1, 0, df160Trim, 0, 4096, nil)
		k.refused(1, 0, df160Zero, 0, 4096, nil)
		k.ok(0, df160Flush, 0, 0, nil)
		k.close()
	}

	// The old way in, with and without the padding.
	for _, cf := range []byte{1, 3} {
		k = &df160Client{t: t}
		c, err := net.Dial("unix", sock)
		mustOK(t, err)
		k.c = c
		k.read(18)
		k.write([]byte{0, 0, 0, cf})
		k.sendOpt(1, []byte(vol+"@head"))
		n := 10
		if cf == 1 {
			n += 124
		}
		if h := k.read(n); df160BE.Uint64(h) != size || df160BE.Uint16(h[8:]) != 1|2|4|8 || !volIsZeroAny(h[10:]) {
			t.Fatalf("export name: %x", h)
		}
		k.ok(0, df160Read, size-5, 5, nil)
		k.close()
	}
	k = df160Dial(t, sock)
	k.sendOpt(1, []byte("nope"))
	k.eof()
	k = df160Dial(t, sock)
	k.want(1, 2, []byte("goodbye"))
	k.eof()
	c, err := net.Dial("unix", sock)
	mustOK(t, err)
	k = &df160Client{t: t, c: c}
	k.read(18)
	k.write([]byte{0, 0, 0, 7}) // a flag that does not exist
	k.eof()
	k = df160Dial(t, sock)
	k.write([]byte("NOTANOPTION....."))
	k.eof()

	// Without permission to write, the volume's name means its head. A list of volumes hides the others.
	sock, _, _ = df160Serve(t, nbdStore{s}, false, other)
	k = df160Dial(t, sock)
	k.want(df160Unknown, 7, df160Go(vol))
	if r := k.want(1, 3, nil); len(r) != 2 || string(r[0].data[4:]) != other {
		t.Fatalf("list: %v", r)
	}
	if k.open("", false); k.size != 5000 || k.flags&2 == 0 {
		t.Fatalf("the default export: %d bytes, flags %#x", k.size, k.flags)
	}
}

// df160Requests drives one writable export of size bytes, all zero, through every request.
func df160Requests(t *testing.T, sock, vol string, size int, structured bool) {
	k := df160Dial(t, sock).open(vol, structured)
	want := make([]byte, size)
	rng := rand.New(rand.NewPCG(160, uint64(size)))
	same := func(off, n int) {
		t.Helper()
		if r := k.ok(0, df160Read, uint64(off), uint32(n), nil); !bytes.Equal(r.data, want[off:off+n]) {
			t.Fatalf("%d bytes at %d differ", n, off)
		}
	}
	write := func(flags uint16, off, n int) {
		t.Helper()
		p := df140Payload(rng, n)
		copy(want[off:], p)
		k.ok(flags, df160Write, uint64(off), uint32(n), p)
	}
	write(0, 0, 5)
	write(1, 4090, 9000)
	write(0, 1<<20-3, 2<<20+6) // several pieces
	write(0, size-3, 3)
	same(0, size)
	same(1<<20-1, 2)
	same(1<<20+17, 1<<20)

	// Zeroes and trims.
	k.ok(0, df160Zero, 1<<20, 300000, nil)
	clear(want[1<<20:][:300000])
	k.ok(2, df160Zero, 1<<20+400000, 100000, nil)
	clear(want[1<<20+400000:][:100000])
	k.ok(1|16, df160Zero, 3000, 2000, nil)
	clear(want[3000:5000])
	k.ok(1, df160Trim, 2<<20-10, 8202, nil) // whole blocks go, the edges stay
	clear(want[2<<20:][:8192])
	k.ok(0, df160Trim, 4097, 4095+4095, nil) // no whole block
	k.ok(0, df160Flush, 0, 0, nil)
	same(0, size)
	if structured {
		if r := k.ok(0, df160Read, 4<<20, 2<<20, nil); r.holes != 2 {
			t.Fatalf("%d of 2 empty pieces came as holes", r.holes)
		}
		if r := k.ok(4, df160Read, 1<<20-100, 1<<20, nil); r.chunks != 1 || !bytes.Equal(r.data, want[1<<20-100:][:1<<20]) {
			t.Fatalf("DF: %d chunks", r.chunks)
		}
		k.refused(75, 4, df160Read, 0, 1<<20+1, nil)

		// Allocation: every byte is covered, zeros are zeros, one means one.
		holes, zeros := 0, 0
		for off := 0; off < size; {
			r := k.ok(0, df160Status, uint64(off), uint32(size-off), nil)
			one := k.ok(8, df160Status, uint64(off), uint32(min(size-off, 5000)), nil)
			if len(r.status) == 0 || len(one.status) != 1 || one.status[0][0] > 5000 || one.status[0][1] != r.status[0][1] {
				t.Fatalf("status at %d: %v, one: %v", off, r.status, one.status)
			}
			for _, e := range r.status {
				if e[0] == 0 || e[1]&2 != 0 && !volIsZeroAny(want[off:off+int(e[0])]) {
					t.Fatalf("%d bytes at %d are not zero", e[0], off)
				}
				if e[1] == 3 {
					holes += int(e[0])
				} else if e[1] == 2 {
					zeros += int(e[0])
				}
				off += int(e[0])
			}
			if off > size {
				t.Fatalf("status past the end: %d", off)
			}
		}
		if holes < size-(4<<20) || zeros < 90000 { // NO_HOLE keeps its range allocated
			t.Fatalf("%d bytes of holes, %d of explicit zeros", holes, zeros)
		}
	}

	// Refusals leave the connection in step and the volume as it was.
	big := make([]byte, 32<<20+1)
	end := uint64(size)
	for _, c := range []struct {
		errno      uint32
		flags, typ uint16
		off        uint64
		n          uint32
		p          []byte
	}{
		{28, 0, df160Write, end - 1, 2, []byte("xy")},
		{28, 0, df160Write, 1<<64 - 1, 2, []byte("xy")},
		{28, 0, df160Zero, end - 1, 2, nil},
		{28, 0, df160Zero, 1 << 63, 1, nil},
		{22, 0, df160Read, end - 1, 2, nil},
		{22, 0, df160Read, end + 1, 0, nil},
		{22, 0, df160Trim, end, 1, nil},
		{22, 0, df160Status, end, 1, nil},
		{22, 0, df160Status, 0, 0, nil},
		{22, 0, df160Flush, 1, 0, nil},
		{22, 2, df160Write, 0, 2, []byte("xy")}, // NO_HOLE is not for writes
		{22, 1 << 5, df160Read, 0, 1, nil},
		{22, 16, df160Trim, 0, 4096, nil},
		{22, 0, 5, 0, 4096, nil}, // CACHE was not offered
		{22, 0, 8, 0, 4096, nil},
		{22, 0, 99, 0, 0, nil},
		{map[bool]uint32{true: 28, false: 22}[size < len(big)], 0, df160Write, 0, uint32(len(big)), big},
		{22, 0, df160Read, 0, uint32(len(big)), nil},
	} {
		k.refused(c.errno, c.flags, c.typ, c.off, c.n, c.p)
	}
	if !structured {
		k.refused(22, 4, df160Read, 0, 10, nil)
		k.refused(22, 0, df160Status, 0, 4096, nil)
	}
	for _, typ := range []uint16{df160Read, df160Write, df160Trim, df160Zero} {
		k.ok(1, typ, end, 0, nil) // empty requests are harmless
	}
	same(0, size)
	k.close()
}

func TestDF160Requests(t *testing.T) {
	for _, structured := range []bool{true, false} {
		t.Run(fmt.Sprintf("structured=%v", structured), func(t *testing.T) {
			dir := t.TempDir()
			s := OpenStoreT(t, dir)
			defer func() { s.Close() }()
			vol := df160Volume(t, s, 6<<20+77)
			sock, _, _ := df160Serve(t, nbdStore{s}, true)
			df160Requests(t, sock, vol, 6<<20+77, structured)
			if res, err := s.Verify(true); err != nil || !res.OK() {
				t.Fatalf("verify: %v %+v", err, res)
			}
		})
	}
}

// Requests in flight are answered whatever order they finish in, with little memory, and none is lost.
func TestDF160Pipeline(t *testing.T) {
	old := nbdConnBytes
	nbdConnBytes = 2 << 20
	defer func() { nbdConnBytes = old }()
	df149Small(t, 512<<10, 2<<20, 256<<10)
	s := OpenStoreT(t, t.TempDir())
	defer s.Close()
	const size, clients, each = 8 << 20, 4, 200
	const flight = 500 // requests that one more client has under way in the last part
	vol := df160Volume(t, s, size+flight*4096)
	sock, _, _ := df160Serve(t, nbdStore{s}, true)
	want := make([]byte, size+flight*4096)
	var wg sync.WaitGroup
	for i := range clients { // each owns a quarter of the rest
		c := df160Dial(t, sock).open(vol, i%2 == 0)
		base := i * size / clients
		mine := want[base:][:size/clients]
		wg.Add(1)
		go func() {
			defer wg.Done()
			rng := rand.New(rand.NewPCG(uint64(i), 160))
			for range each {
				n := 1 + rng.IntN(30000)
				if rng.IntN(20) == 0 {
					n = 1 + rng.IntN(len(mine))
				}
				off := rng.IntN(len(mine) - n + 1)
				at, fua := uint64(base+off), uint16(rng.IntN(10)/9)
				switch k := rng.IntN(10); {
				case k < 6:
					p := df140Payload(rng, n)
					copy(mine[off:], p)
					c.ok(fua, df160Write, at, uint32(n), p)
				case k < 7:
					clear(mine[off:][:n])
					c.ok(fua, df160Zero, at, uint32(n), nil)
				case k < 8:
					c.ok(0, df160Flush, 0, 0, nil)
				default:
					if r := c.ok(0, df160Read, at, uint32(n), nil); !bytes.Equal(r.data, mine[off:][:n]) {
						t.Errorf("client %d: %d bytes at %d differ", i, n, at)
						return
					}
				}
			}
		}()
	}
	raw := df160Dial(t, sock).open(vol, false)
	rng := rand.New(rand.NewPCG(9, 160))
	copy(want[size:], df140Payload(rng, flight*4096))
	for _, typ := range []uint16{df160Write, df160Read} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range flight {
				var p []byte
				if typ == df160Write {
					p = want[size+i*4096:][:4096]
				}
				raw.send(0, typ, uint64(size+i*4096), 4096, p)
			}
		}()
		first, seen := uint64(0), map[uint64]bool{}
		if typ == df160Read {
			first = flight
		}
		for range flight {
			h := raw.read(16)
			i := df160BE.Uint64(h[8:])>>32 - first - 1
			if df160BE.Uint32(h) != 0x67446698 || df160BE.Uint32(h[4:]) != 0 || seen[i] || i >= flight {
				t.Fatalf("reply %x", h)
			}
			seen[i] = true
			if typ == df160Read && !bytes.Equal(raw.read(4096), want[size+i*4096:][:4096]) {
				t.Fatalf("read %d differs", i)
			}
		}
	}
	wg.Wait()
	if r := df160Dial(t, sock).open(vol, true).ok(0, df160Read, 0, uint32(len(want)), nil); !bytes.Equal(r.data, want) {
		t.Fatal("the volume differs from what was acknowledged")
	}
}

func TestDF160Sharing(t *testing.T) {
	dir := t.TempDir()
	s := OpenStoreT(t, dir)
	defer func() { s.Close() }()
	l := newDF149Lab(t, s)
	vol := df160Volume(t, s, 1<<20)
	sock, _, _ := df160Serve(t, nbdStore{s}, true)
	gens := func() []uint64 {
		g, err := s.VolumeGenerations(vol)
		mustOK(t, err)
		return g
	}

	a, b := df160Dial(t, sock).open(vol, true), df160Dial(t, sock).open(vol, false)
	head := df160Dial(t, sock).open(vol+"@head", false)
	a.ok(0, df160Write, 100, 5, []byte("hello"))
	if r := b.ok(0, df160Read, 100, 5, nil); string(r.data) != "hello" {
		t.Fatalf("the other connection reads %q", r.data)
	}
	b.ok(0, df160Flush, 0, 0, nil) // covers a's write
	if info, err := s.VolumeLog(vol); err != nil || info.Records != 1 {
		t.Fatalf("the flush log: %+v %v", info, err)
	}
	a.ok(1, df160Write, 200, 5, []byte("fua..")) // durable by itself
	if info, err := s.VolumeLog(vol); err != nil || info.Records != 2 {
		t.Fatalf("the flush log: %+v %v", info, err)
	}
	l.refused("VolumeBusy", "POST", "open", "", map[string]any{"volume": vol, "mode": "write"})
	l.refused("VolumeBusy", "DELETE", "delete", "volume="+vol, nil)
	if k := df160Dial(t, sock); true { // INFO while the volume is in use
		if k.export(k.want(1, 6, df160Go(vol))); k.size != 1<<20 {
			t.Fatalf("INFO: %d bytes", k.size)
		}
	}
	if g := gens(); len(g) != 1 {
		t.Fatalf("generations %v before anything was published", g)
	}

	// A snapshot of the volume in use, by its name, also from the command line's client.
	p := l.must("POST", "publish", "volume="+vol, nil)
	snap := fmt.Sprintf("%s@%d", vol, uint64(p["generation"].(float64)))
	a.ok(0, df160Write, 100, 5, []byte("later"))
	mustOK(t, l.c.command("publish", vol, volArgs{}))
	a.ok(0, df160Write, 100, 5, []byte("last!"))
	l.refused("InvalidArgument", "POST", "publish", "volume="+vol+"&handle=ab", nil)
	pin := df160Dial(t, sock).open(snap, false)
	if r := pin.ok(0, df160Read, 100, 5, nil); string(r.data) != "hello" {
		t.Fatalf("the snapshot reads %q", r.data)
	}
	if r := head.ok(0, df160Read, 100, 5, nil); !volIsZeroAny(r.data) {
		t.Fatalf("an attached reader moved: %q", r.data)
	}
	if r := df160Dial(t, sock).open(vol+"@head", false).ok(0, df160Read, 100, 5, nil); string(r.data) != "later" {
		t.Fatalf("the new head reads %q", r.data)
	}

	// The writer ends with its last connection, however that goes. At end of file the result is published.
	a.close()
	b.ok(0, df160Write, 300, 3, []byte("abc"))
	before := len(gens())
	b.close()
	if g := gens(); len(g) != before+1 {
		t.Fatalf("generations %v after the last disconnect, %d before", g, before)
	}
	l.refused("NoSuchHandle", "POST", "publish", "volume="+vol, nil)
	k := df160Dial(t, sock).open(vol+"@head", false)
	if r := k.ok(0, df160Read, 0, 1000, nil); string(r.data[100:105]) != "last!" || string(r.data[200:205]) != "fua.." || string(r.data[300:303]) != "abc" {
		t.Fatalf("published %q", r.data[100:303])
	}
	before = len(gens())
	k = df160Dial(t, sock).open(vol, false) // an attachment that edits nothing leaves nothing
	k.ok(0, df160Read, 0, 1000, nil)
	k.close()
	if g := gens(); len(g) != before {
		t.Fatalf("generations %v, %d before", g, before)
	}
	k = df160Dial(t, sock).open(vol, false)
	k.ok(0, df160Write, 0, 7, []byte("dropped"))
	k.send(0, df160Write, 500, 100, []byte("only a part of the payload"))
	k.c.Close()
	k = df160Dial(t, sock).open(vol, false) // waits for the old session's end
	if r := k.ok(0, df160Read, 0, 600, nil); string(r.data[:7]) != "dropped" || !volIsZeroAny(r.data[500:]) {
		t.Fatalf("after a lost connection: %q", r.data[:7])
	}

	// A native client takes the volume over: the disk is gone for its clients, and new ones are refused until they left.
	k.ok(0, df160Write, 0, 7, []byte("mine..."))
	h := l.must("POST", "open", "", map[string]any{"volume": vol, "mode": "write", "take_over": true})["handle"].(string)
	k.refused(108, 0, df160Write, 0, 7, []byte("late..."))
	k.refused(108, 0, df160Flush, 0, 0, nil)
	l.must("POST", "close", "handle="+h, nil)
	df160Dial(t, sock).want(df160Policy, 7, df160Go(vol))
	k.close()
	k = df160Dial(t, sock).open(vol, false)
	if r := k.ok(0, df160Read, 0, 7, nil); string(r.data) != "mine..." {
		t.Fatalf("after the takeover: %q", r.data)
	}
}

// After a failed flush every request fails, for later clients too, until all have left; the next session starts from
// what is durable.
func TestDF160FailedSession(t *testing.T) {
	s := OpenStoreT(t, t.TempDir())
	defer s.Close()
	vol := df160Volume(t, s, 1<<20)
	sock, n, _ := df160Serve(t, nbdStore{s}, true)
	a, b := df160Dial(t, sock).open(vol, true), df160Dial(t, sock).open(vol, false)
	a.ok(1, df160Write, 0, 4, []byte("safe"))
	a.ok(0, df160Write, 0, 4, []byte("lost"))
	n.mu.Lock()
	sess := n.exports[vol].dev.(*nbdLocal).h.sess
	n.mu.Unlock()
	sess.mu.Lock()
	sess.log.f.Close() // the disk goes away
	sess.mu.Unlock()
	a.refused(5, 0, df160Flush, 0, 0, nil)
	b.refused(5, 0, df160Read, 0, 4, nil)
	b.refused(5, 0, df160Write, 0, 4, []byte("more"))
	df160Dial(t, sock).want(df160Policy, 7, df160Go(vol))
	a.close()
	b.refused(5, 1, df160Write, 0, 4, []byte("more"))
	b.close()
	a = df160Dial(t, sock).open(vol, true)
	if r := a.ok(0, df160Read, 0, 4, nil); string(r.data) != "safe" {
		t.Fatalf("recovered %q", r.data)
	}
	// Out of space is not the end of the session.
	s.space.mu.Lock()
	old := s.space.floor
	s.space.floor = 1 << 62
	s.space.mu.Unlock()
	a.refused(28, 0, df160Write, 0, 4, []byte("full"))
	s.space.mu.Lock()
	s.space.floor = old
	s.space.mu.Unlock()
	a.ok(0, df160Write, 0, 4, []byte("room"))
}

// A crash after a flush: the next server offers what was flushed, and its size.
func TestDF160CrashRecovery(t *testing.T) {
	dir := t.TempDir()
	s := OpenStoreT(t, dir)
	vol := df160Volume(t, s, 1<<20)
	d := df149Session(t, s, vol, 1)
	_, err := d.Resize(2 << 20)
	mustOK(t, err)
	mustOK(t, d.Flush())
	mustOK(t, os.CopyFS(filepath.Join(dir, "../copy"), os.DirFS(dir))) // what a kill leaves
	mustOK(t, d.Close())
	mustOK(t, s.Close())
	s = OpenStoreT(t, filepath.Join(dir, "../copy"))
	defer s.Close()
	sock, _, _ := df160Serve(t, nbdStore{s}, true)
	k := df160Dial(t, sock)
	k.export(k.want(1, 6, df160Go(vol)))
	if k.size != 2<<20 {
		t.Fatalf("INFO: %d bytes", k.size)
	}
	if k.open(vol, false); k.size != 2<<20 {
		t.Fatalf("GO: %d bytes", k.size)
	}
}

func TestDF160Remote(t *testing.T) {
	s := OpenStoreT(t, t.TempDir())
	defer s.Close()
	l := newDF149Lab(t, s)
	const size = 6<<20 + 77
	vol := df160Volume(t, s, size)
	sock, _, _ := df160Serve(t, nbdRemote{l.c}, true, vol)
	df160Requests(t, sock, vol, size, true)
	k := df160Dial(t, sock).open("", true)
	k.ok(0, df160Write, 0, 4, []byte("edit"))
	l.refused("VolumeBusy", "POST", "open", "", map[string]any{"volume": vol, "mode": "write"})
	p := l.must("POST", "publish", "volume="+vol, nil)
	r := df160Dial(t, sock).open(fmt.Sprintf("%s@%v", vol, p["generation"]), false)
	r.refused(1, 0, df160Write, 0, 1, []byte("x"))
	if got := r.ok(0, df160Read, 0, 4, nil); string(got.data) != "edit" {
		t.Fatalf("the snapshot reads %q", got.data)
	}
	r.ok(0, df160Flush, 0, 0, nil)
	df160Dial(t, sock).want(df160Unknown, 7, df160Go(vol+"@99"))
	// The server closes the handle behind the adapter's back.
	h := l.must("POST", "open", "", map[string]any{"volume": vol, "mode": "write", "take_over": true})["handle"].(string)
	k.refused(108, 0, df160Flush, 0, 0, nil)
	df160Dial(t, sock).want(df160Policy, 7, df160Go(vol))
	k.close()
	l.must("POST", "close", "handle="+h, nil)
	df160Dial(t, sock).open(vol, true).close()
}

// An edit without an answer ends the device: it is not sent twice, and nothing after it is accepted.
func TestDF160RemoteLostAnswer(t *testing.T) {
	s := OpenStoreT(t, t.TempDir())
	defer s.Close()
	l := newDF149Lab(t, s)
	vol := df160Volume(t, s, 1<<20)
	var lose atomic.Bool
	var writes atomic.Int32
	front := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/write") {
			writes.Add(1)
			if lose.Load() {
				l.srv.ServeHTTP(httptest.NewRecorder(), r)
				panic(http.ErrAbortHandler)
			}
		}
		l.srv.ServeHTTP(w, r)
	}))
	defer front.Close()
	c := l.c
	c.cfg.Endpoint = front.URL
	sock, n, _ := df160Serve(t, nbdRemote{c}, true, vol)
	k := df160Dial(t, sock).open(vol, true)
	k.ok(0, df160Write, 0, 3, []byte("one"))
	lose.Store(true)
	k.refused(5, 0, df160Write, 0, 3, []byte("two"))
	lose.Store(false)
	k.refused(5, 0, df160Write, 0, 3, []byte("tri"))
	k.refused(5, 0, df160Flush, 0, 0, nil)
	n.mu.Lock()
	dev := n.exports[vol].dev.(*nbdRemoteDevice)
	n.mu.Unlock()
	if err := dev.Flush(); err == nil || strings.Contains(err.Error(), dev.handle) {
		t.Fatalf("the error should not name the handle: %v", err)
	}
	if n := writes.Load(); n != 2 {
		t.Fatalf("%d writes reached the server, want 2", n)
	}
	k.close()
	k = df160Dial(t, sock).open(vol, true) // the handle was closed, so nothing can still arrive
	if r := k.ok(0, df160Read, 0, 3, nil); string(r.data) != "two" {
		t.Fatalf("read %q", r.data)
	}
}

func TestDF160SocketAndShutdown(t *testing.T) {
	old := nbdMaxConns
	nbdMaxConns = 3
	defer func() { nbdMaxConns = old }()
	dir := t.TempDir()
	s := OpenStoreT(t, dir)
	defer func() { s.Close() }()
	vol := df160Volume(t, s, 64<<20)
	d := df149Session(t, s, vol, 1)
	_, err := d.WriteAt(bytes.Repeat([]byte("data"), 256<<10), 0)
	mustOK(t, err)
	mustOK(t, d.Close())
	sock := filepath.Join(t.TempDir(), "nbd")
	mustOK(t, os.WriteFile(sock, []byte("a file"), 0o600))
	n := newNBDServer(nbdStore{s}, true, nil)
	if _, err := n.start(sock); err == nil {
		t.Fatal("a file was replaced by the socket")
	}
	mustOK(t, os.Remove(sock))
	dead, err := net.Listen("unix", sock) // what a killed server leaves
	mustOK(t, err)
	dead.(*net.UnixListener).SetUnlinkOnClose(false)
	mustOK(t, dead.Close())
	stop, err := n.start(sock)
	mustOK(t, err)
	if fi, err := os.Stat(sock); err != nil || fi.Mode().Perm() != 0o600 || fi.Mode()&os.ModeSocket == 0 {
		t.Fatalf("socket: %v %v", fi, err)
	}
	if left, _ := filepath.Glob(filepath.Join(filepath.Dir(sock), ".nbd-*")); len(left) != 0 {
		t.Fatalf("left behind: %v", left)
	}
	if _, err := newNBDServer(nbdStore{s}, true, nil).start(sock); err == nil {
		t.Fatal("a socket in use was taken")
	}

	a := df160Dial(t, sock).open(vol, true)
	idle := df160Dial(t, sock)
	stuck := df160Dial(t, sock).open(vol+"@2", true)
	for i := 0; ; i++ { // the fourth is turned away
		c, err := net.Dial("unix", sock)
		mustOK(t, err)
		c.SetDeadline(time.Now().Add(10 * time.Second))
		_, err = io.ReadFull(c, make([]byte, 18))
		c.Close()
		if err != nil {
			break
		}
		if i > 100 { // the probe of start above may have held a place for a moment
			t.Fatal("no limit on connections")
		}
		time.Sleep(10 * time.Millisecond)
	}
	a.ok(0, df160Write, 5, 9, []byte("unflushed"))
	go func() { // asks for much and never reads
		for range 64 {
			b := append([]byte{0x25, 0x60, 0x95, 0x13, 0, 4, 0, 0}, make([]byte, 16)...)
			if _, err := stuck.c.Write(df160BE.AppendUint32(b, 1<<20)); err != nil {
				return
			}
		}
	}()
	for full := false; !full; time.Sleep(time.Millisecond) { // the server has read them and is stuck with the answers
		n.mu.Lock()
		for c := range n.conns {
			c.mu.Lock()
			full = full || c.left < 1<<20
			c.mu.Unlock()
		}
		n.mu.Unlock()
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	start := time.Now()
	stop(ctx)
	if d := time.Since(start); d < 900*time.Millisecond || d > 20*time.Second {
		t.Fatalf("shutdown took %s", d)
	}
	a.eof()
	idle.eof()
	if _, err := os.Stat(sock); !os.IsNotExist(err) {
		t.Fatalf("the socket is still there: %v", err)
	}
	mustOK(t, s.Close())
	s = OpenStoreT(t, dir)
	if got := df149Read(t, s, vol, 0); string(got[5:14]) != "unflushed" {
		t.Fatalf("a clean stop lost %q", got[5:14])
	}
}

func TestDF160Descriptors(t *testing.T) {
	dec := func(p []byte) (out [][2]uint32) {
		for ; len(p) > 0; p = p[8:] {
			out = append(out, [2]uint32{df160BE.Uint32(p), df160BE.Uint32(p[4:])})
		}
		return out
	}
	ext := []VolumeExtent{{Off: 10, Len: 5}, {Off: 15, Len: 5, Zero: true}, {Off: 30, Len: 10}}
	if got := dec(nbdDescriptors(ext, 0, 50, false)); !slices.Equal(got, [][2]uint32{{10, 3}, {5, 0}, {5, 2}, {10, 3}, {10, 0}, {10, 3}}) {
		t.Fatal(got)
	}
	if got := dec(nbdDescriptors(ext[2:], 30, 40, true)); !slices.Equal(got, [][2]uint32{{10, 0}}) {
		t.Fatal(got)
	}
	if got := dec(nbdDescriptors(nil, 7, 9, true)); !slices.Equal(got, [][2]uint32{{2, 3}}) {
		t.Fatal(got)
	}
	for err, want := range map[error]uint32{syscall.ENOSPC: 28, errSpaceFloor: 28, errVolumeFailed: 5, fmt.Errorf("%w: %w", errVolumeFailed, syscall.ENOSPC): 5,
		errVolumeClosed: 108, errStoreClosed: 108, &volAPIError{"NoSuchHandle", ""}: 108, &volAPIError{"InsufficientStorage", ""}: 28,
		&volAPIError{"SessionFailed", ""}: 5, io.ErrUnexpectedEOF: 5} {
		if got := nbdErrno(err); got != want {
			t.Errorf("%v: %d, want %d", err, got, want)
		}
	}
}

// Whatever a client sends, the server answers in bounds, ends the connection when the client does, and frees the volume.
func FuzzDF160Connection(f *testing.F) {
	hello := []byte{0, 0, 0, 3}
	opt := func(o byte, d []byte) []byte {
		return append(df160BE.AppendUint32(append([]byte("IHAVEOPT"), 0, 0, 0, o), uint32(len(d))), d...)
	}
	req := func(flags, typ uint16, off uint64, n uint32, p string) []byte {
		b := df160BE.AppendUint16(df160BE.AppendUint16([]byte{0x25, 0x60, 0x95, 0x13}, flags), typ)
		return append(df160BE.AppendUint32(df160BE.AppendUint64(append(b, "cookie.."...), off), n), p...)
	}
	const vol = "vol"
	in := slices.Concat(hello, opt(8, nil), opt(10, df160Meta(vol, "base:allocation")), opt(6, df160Go(vol, 1, 3)), opt(7, df160Go(vol, 3)))
	f.Add(slices.Concat(in, req(1, 1, 5, 4, "data"), req(0, 0, 0, 9000, ""), req(8, 7, 0, 65536, ""), req(0, 4, 0, 8192, ""), req(2, 6, 1, 9000, ""), req(0, 3, 0, 0, ""), req(0, 2, 0, 0, "")))
	f.Add(slices.Concat(hello, opt(3, nil), opt(1, []byte(vol)), req(0, 0, 65530, 6, ""), req(0, 1, 65530, 7, "too far"), req(9, 9, 1<<63, 1<<31, "")))
	f.Add(slices.Concat(in, req(0, 1, 0, 9000, "the client dies here")))
	f.Add(slices.Concat(hello, opt(2, nil)))
	f.Fuzz(func(t *testing.T, in []byte) {
		dev := &df160Mem{data: make([]byte, 65536)}
		n := newNBDServer(dev, true, nil)
		a, b := net.Pipe()
		c := n.conn(b)
		done := make(chan struct{})
		go func() { c.run(); close(done) }()
		go func() {
			a.Write(in)
			a.SetWriteDeadline(time.Unix(1, 0))
			time.Sleep(time.Millisecond)
			b.SetReadDeadline(time.Unix(1, 0))
		}()
		out, _ := io.Copy(io.Discard, a)
		<-done
		if limit := int64(200 + 40*len(in) + 70000*(len(in)/28+1)); out > limit {
			t.Fatalf("%d bytes in, %d out", len(in), out)
		}
		if dev.held.Load() != 0 || len(n.exports) != 0 || c.left != c.limit {
			t.Fatalf("%d devices open, %d exports, %d bytes of room", dev.held.Load(), len(n.exports), c.left)
		}
	})
}

// df160Mem is a backend and a device in memory.
type df160Mem struct {
	mu   sync.RWMutex
	data []byte
	held atomic.Int32
}

type df160MemDev struct{ *df160Mem }

func (m *df160Mem) in() VolumeDeviceInfo {
	return VolumeDeviceInfo{Volume: "vol", Generation: 1, Size: int64(len(m.data)), Block: 4096}
}
func (m *df160Mem) volumes() ([]VolumeDeviceInfo, error) { return []VolumeDeviceInfo{m.in()}, nil }
func (m *df160Mem) info(vol string, gen uint64, _ bool) (VolumeDeviceInfo, error) {
	if vol != "vol" || gen > 1 {
		return VolumeDeviceInfo{}, errNoSuchVolume
	}
	return m.in(), nil
}

func (m *df160Mem) open(vol string, gen uint64, _ bool) (VolumeDevice, error) {
	if _, err := m.info(vol, gen, false); err != nil {
		return nil, err
	}
	m.held.Add(1)
	return df160MemDev{m}, nil
}

func (d df160MemDev) Info() VolumeDeviceInfo { return d.in() }
func (d df160MemDev) Close() error           { d.held.Add(-1); return nil }
func (d df160MemDev) Flush() error           { return nil }
func (d df160MemDev) ReadAt(p []byte, off int64) (int, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return copy(p, d.data[off:off+int64(len(p))]), nil
}
func (d df160MemDev) WriteAt(p []byte, off int64) (int, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	return copy(d.data[off:off+int64(len(p))], p), nil
}
func (d df160MemDev) WriteZeroes(off, n int64) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	clear(d.data[off : off+n])
	return nil
}
func (d df160MemDev) Discard(off, n int64) error { return d.WriteZeroes(off, n) }
func (d df160MemDev) Extents(off, n int64, max int) ([]VolumeExtent, int64, error) {
	return []VolumeExtent{{Off: off, Len: n}}, off + n, nil
}
