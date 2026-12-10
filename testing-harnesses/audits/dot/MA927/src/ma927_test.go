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

type ma927Record struct {
	sha    [32]byte
	length uint32
	tag    int32
}
type ma927Body struct {
	sha    [32]byte
	length uint32
}
type ma927Order struct {
	id  uint32
	tag int32
}
type ma927Layout struct {
	inline   []ma927Record
	bodies   []ma927Body
	order    []ma927Order
	cid      [][]byte
	prefixes [][]byte
}

func ma927New(p *carRep, layout int) *ma927Layout {
	v := &ma927Layout{prefixes: p.prefixes}
	var m map[ma927Body]uint32
	if layout == 1 {
		v.inline = make([]ma927Record, 0, len(p.refs))
	} else {
		v.order = make([]ma927Order, 0, len(p.refs))
		m = make(map[ma927Body]uint32)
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
			v.inline = append(v.inline, ma927Record{x.sum, uint32(x.length), tag})
			continue
		}
		body := ma927Body{x.sum, uint32(x.length)}
		id, ok := m[body]
		if !ok {
			id = uint32(len(v.bodies))
			m[body] = id
			v.bodies = append(v.bodies, body)
		}
		v.order = append(v.order, ma927Order{id, tag})
	}
	if layout == 2 && cap(v.bodies) > len(v.bodies) {
		// A direct parser knows the unique table count up front. Model that
		// steady-state allocation rather than charging conversion scratch.
		exact := make([]ma927Body, len(v.bodies))
		copy(exact, v.bodies)
		v.bodies = exact
	}
	return v
}
func (v *ma927Layout) fields(i int) ([32]byte, uint32, int32) {
	if v.inline != nil {
		r := &v.inline[i]
		return r.sha, r.length, r.tag
	}
	o := v.order[i]
	b := &v.bodies[o.id]
	return b.sha, b.length, o.tag
}
func (v *ma927Layout) exactCid(tag int32, h [32]byte) []byte {
	if tag < 0 {
		return v.cid[-tag-1]
	}
	return append(append([]byte(nil), v.prefixes[tag]...), h[:]...)
}
func (v *ma927Layout) footprint() int64 {
	n := int64(unsafe.Sizeof(*v)) + int64(cap(v.inline))*int64(unsafe.Sizeof(ma927Record{})) + int64(cap(v.bodies))*int64(unsafe.Sizeof(ma927Body{})) + int64(cap(v.order))*int64(unsafe.Sizeof(ma927Order{}))
	n += int64(cap(v.prefixes)+cap(v.cid)) * int64(unsafe.Sizeof([]byte(nil)))
	for _, s := range v.prefixes {
		n += int64(cap(s))
	}
	for _, s := range v.cid {
		n += int64(cap(s))
	}
	return n
}
func ma927CPU() int64 {
	var u syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &u); e != nil {
		panic(e)
	}
	return (u.Utime.Sec+u.Stime.Sec)*1_000_000 + u.Utime.Usec + u.Stime.Usec
}

var ma927Receipt uint64

func TestMA927CARReadLayout(t *testing.T) {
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
			views := [3]*ma927Layout{nil, ma927New(p, 1), ma927New(p, 2)}
			for _, v := range views[1:] {
				for j := range p.refs {
					r := &p.refs[j]
					h, l, x := v.fields(j)
					if h != r.sum || int64(l) != r.length || !bytes.Equal(v.exactCid(x, h), p.cidOf(r)) {
						t.Fatal("metadata view differs")
					}
				}
			}
			t.Logf("capacity %s digest=%x parsed=%d snug=%d inline=%d shared=%d", fixture.name, sha256.Sum256(archive), orig, orig-int64(cap(p.refs)-len(p.refs))*int64(unsafe.Sizeof(carRef{})), views[1].footprint(), views[2].footprint())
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
						base, cpu0 := time.Now(), ma927CPU()
						var out uint64
						for repeat := 0; repeat < 16; repeat++ {
							m := repeat % 32
							switch mode {
							case "length":
								switch arm {
								case 0:
									for i := range p.refs {
										out += uint64(p.refs[i].length)
									}
								case 1:
									for i := range views[1].inline {
										out += uint64(views[1].inline[i].length)
									}
								case 2:
									for i := range views[2].order {
										out += uint64(views[2].bodies[views[2].order[i].id].length)
									}
								}
							case "digest":
								switch arm {
								case 0:
									for i := range p.refs {
										r := &p.refs[i]
										out += uint64(r.length) + uint64(r.sum[m])
									}
								case 1:
									for i := range views[1].inline {
										r := &views[1].inline[i]
										out += uint64(r.length) + uint64(r.sha[m])
									}
								case 2:
									for i := range views[2].order {
										r := &views[2].bodies[views[2].order[i].id]
										out += uint64(r.length) + uint64(r.sha[m])
									}
								}
							case "random":
								switch arm {
								case 0:
									for _, k := range pick {
										r := &p.refs[k]
										out += uint64(r.length) + uint64(r.sum[m])
									}
								case 1:
									for _, k := range pick {
										r := &views[1].inline[k]
										out += uint64(r.length) + uint64(r.sha[m])
									}
								case 2:
									for _, k := range pick {
										r := &views[2].bodies[views[2].order[k].id]
										out += uint64(r.length) + uint64(r.sha[m])
									}
								}
							}
						}

						wall, cpu := time.Since(base).Microseconds(), ma927CPU()-cpu0
						if round == 0 && j == 0 {
							exp = out
						} else if exp != out {
							t.Fatal("benchmark work receipt differs")
						}
						ma927Receipt = out
						t.Logf("MA927 shape=%s mode=%s round=%d arm=%d cpu=%d wall=%d", fixture.name, mode, round, arm, cpu, wall)
					}
				}
			}
		})
	}
}
