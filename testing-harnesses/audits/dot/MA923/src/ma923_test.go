package main

import (
	"bytes"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/binary"
	"math/rand"
	"runtime"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

type ma923Record struct {
	sha    [32]byte
	length uint32
	tag    int32
}
type ma923Body struct {
	sha    [32]byte
	length uint32
}
type ma923Order struct {
	id  uint32
	tag int32
}
type ma923Layout struct {
	inline   []ma923Record
	bodies   []ma923Body
	order    []ma923Order
	cid      [][]byte
	prefixes [][]byte
}

func ma923New(p *carRep, layout int) *ma923Layout {
	v := &ma923Layout{prefixes: p.prefixes}
	var m map[ma923Body]uint32
	if layout == 1 {
		v.inline = make([]ma923Record, 0, len(p.refs))
	} else {
		v.order = make([]ma923Order, 0, len(p.refs))
		m = make(map[ma923Body]uint32)
	}
	for _, x := range p.refs {
		tag := int32(x.prefix)
		if !x.derived {
			tag = -1 - int32(len(v.cid))
			v.cid = append(v.cid, x.cid)
		}
		if x.length < 0 || x.length > carMaxBlock {
			panic("unexpected length")
		}
		if layout == 1 {
			v.inline = append(v.inline, ma923Record{x.sum, uint32(x.length), tag})
			continue
		}
		body := ma923Body{x.sum, uint32(x.length)}
		id, ok := m[body]
		if !ok {
			id = uint32(len(v.bodies))
			m[body] = id
			v.bodies = append(v.bodies, body)
		}
		v.order = append(v.order, ma923Order{id, tag})
	}
	if layout == 2 && cap(v.bodies) > len(v.bodies) {
		// A direct parser knows the unique table count up front. Model that
		// steady-state allocation rather than charging conversion scratch.
		exact := make([]ma923Body, len(v.bodies))
		copy(exact, v.bodies)
		v.bodies = exact
	}
	return v
}
func (v *ma923Layout) fields(i int) ([32]byte, uint32, int32) {
	if v.inline != nil {
		r := &v.inline[i]
		return r.sha, r.length, r.tag
	}
	o := v.order[i]
	b := &v.bodies[o.id]
	return b.sha, b.length, o.tag
}
func (v *ma923Layout) exactCid(tag int32, h [32]byte) []byte {
	if tag < 0 {
		return v.cid[-tag-1]
	}
	return append(append([]byte(nil), v.prefixes[tag]...), h[:]...)
}
func (v *ma923Layout) footprint() int64 {
	n := int64(unsafe.Sizeof(*v)) + int64(cap(v.inline))*int64(unsafe.Sizeof(ma923Record{})) + int64(cap(v.bodies))*int64(unsafe.Sizeof(ma923Body{})) + int64(cap(v.order))*int64(unsafe.Sizeof(ma923Order{}))
	n += int64(cap(v.prefixes)+cap(v.cid)) * int64(unsafe.Sizeof([]byte(nil)))
	for _, s := range v.prefixes {
		n += int64(cap(s))
	}
	for _, s := range v.cid {
		n += int64(cap(s))
	}
	return n
}
func ma923CPU() int64 {
	var u syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &u); e != nil {
		panic(e)
	}
	return (u.Utime.Sec+u.Stime.Sec)*1_000_000 + u.Utime.Usec + u.Stime.Usec
}

var ma923Receipt uint64

func TestMA923CARReadLayout(t *testing.T) {
	for _, fixture := range []struct {
		name            string
		n, uniq, except int
	}{{"small", 491, 491, 0}, {"unique", 16391, 16391, 0}, {"mix", 16393, 16393, 3}, {"repeat", 16401, 1603, 9}, {"few", 16373, 255, 5}} {
		t.Run(fixture.name, func(t *testing.T) {
			blocks := repTestBlocks(fixture.uniq, 96, int64(fixture.n))
			starter := repTestCAR(blocks[:1])
			hl, nl := binary.Uvarint(starter)
			archive := append([]byte(nil), starter[:int(hl)+nl]...)
			for i := 0; i < fixture.n; i++ {
				b := blocks[i%len(blocks)]
				cid := repCIDv1(b)
				if i > 0 && fixture.except > 0 && i%fixture.except == 0 {
					h := sha512.Sum512(b)
					cid = append([]byte{1, 0x55, 0x13, 0x40}, h[:]...)
				}
				archive = binary.AppendUvarint(archive, uint64(len(cid)+len(b)))
				archive = append(append(archive, cid...), b...)
			}
			sample, e := buildCAR(bytes.NewReader(archive), int64(len(archive)))
			mustOK(t, e)
			h, b, tail := sample.marshalParts()
			p, e := unmarshalCAR(append(append(h, b...), tail...))
			mustOK(t, e)
			orig := int64(unsafe.Sizeof(*p)) + int64(cap(p.refs))*int64(unsafe.Sizeof(carRef{})) + int64(cap(p.prefixes))*int64(unsafe.Sizeof([]byte(nil)))
			for _, q := range p.prefixes {
				orig += int64(cap(q))
			}
			for i := range p.refs {
				orig += int64(cap(p.refs[i].cid))
			}
			views := [3]*ma923Layout{nil, ma923New(p, 1), ma923New(p, 2)}
			for _, v := range views[1:] {
				for j := range p.refs {
					r := &p.refs[j]
					h, l, x := v.fields(j)
					if h != r.sum || int64(l) != r.length || !bytes.Equal(v.exactCid(x, h), p.cidOf(r)) {
						t.Fatal("metadata view differs")
					}
				}
			}
			t.Logf("capacity %s digest=%x parsed=%d inline=%d shared=%d", fixture.name, sha256.Sum256(archive), orig, views[1].footprint(), views[2].footprint())
			rr := rand.New(rand.NewSource(413 + int64(fixture.n)))
			pick := make([]int, 32768)
			for k := range pick {
				pick[k] = rr.Intn(fixture.n)
			}
			for _, mode := range []string{"digest", "length", "random"} {
				var exp uint64
				for round := range 7 {
					for j := range 3 {
						arm := (j + round) % 3
						runtime.GC()
						base, cpu0 := time.Now(), ma923CPU()
						var out uint64
						for repeat := 0; repeat < 16; repeat++ {
							n := fixture.n
							if mode == "random" {
								n = len(pick)
							}
							for i := 0; i < n; i++ {
								k := i
								if mode == "random" {
									k = pick[i]
								}
								if arm == 0 {
									r := &p.refs[k]
									out += uint64(r.length)
									if mode != "length" {
										out += uint64(r.sum[repeat%32])
									}
								} else {
									if mode == "length" {
										if arm == 1 {
											out += uint64(views[arm].inline[k].length)
										} else {
											out += uint64(views[arm].bodies[views[arm].order[k].id].length)
										}
										continue
									}
									hh, l, _ := views[arm].fields(k)
									out += uint64(l)
									if mode != "length" {
										out += uint64(hh[repeat%32])
									}
								}
							}
						}
						wall, cpu := time.Since(base).Microseconds(), ma923CPU()-cpu0
						if round == 0 && j == 0 {
							exp = out
						} else if exp != out {
							t.Fatal("benchmark work receipt differs")
						}
						ma923Receipt = out
						t.Logf("MA923 shape=%s mode=%s round=%d arm=%d cpu=%d wall=%d", fixture.name, mode, round, arm, cpu, wall)
					}
				}
			}
		})
	}
}
