package main

import (
	"encoding/binary"
	"io"
)

func stockLZ4ReplayFrames1881(w io.Writer, recipe []byte, plain io.Reader, lim hcLz4z3Limits) error {
	lim = lim.norm()
	r := &hcLz4z3_rd{b: recipe}
	var total int64
	for {
		kind, err := r.take(1)
		if err != nil {
			return err
		}
		switch kind[0] {
		case 0:
			n, err := r.uv(1 << 40)
			if err != nil {
				return err
			}
			t, err := r.take(n)
			if err != nil {
				return err
			}
			if err := hcLz4z3_put(w, t); err != nil {
				return err
			}
			if r.i != len(r.b) {
				return hcLz4z3_recipeErr("trailing recipe bytes")
			}
			return nil
		case 2:
			n, err := r.uv(1 << 40)
			if err != nil {
				return err
			}
			t, err := r.take(n)
			if err != nil {
				return err
			}
			if err := hcLz4z3_put(w, t); err != nil {
				return err
			}
		case 1:
			if err := stockLZ4ReplayFrame1881(w, r, plain, lim, &total); err != nil {
				return err
			}
		default:
			return hcLz4z3_recipeErr("stream tag %d", kind[0])
		}
	}
}
func stockLZ4ReplayFrame1881(w io.Writer, r *hcLz4z3_rd, plain io.Reader, lim hcLz4z3Limits, total *int64) error {
	hl, err := r.uv(64)
	if err != nil {
		return err
	}
	hdr, err := r.take(hl)
	if err != nil {
		return err
	}
	d, err := hcLz4z3_parseDescriptor(hdr)
	if err != nil || d.hl != len(hdr) {
		return hcLz4z3_recipeErr("frame header")
	}
	if err := hcLz4z3_put(w, hdr); err != nil {
		return err
	}
	nb, err := r.uv(uint64(lim.MaxBlocks))
	if err != nil {
		return err
	}
	var content []byte
	var lr hcLz4z3_linkRun
	for i := uint64(0); i < nb; i++ {
		tag, err := r.take(1)
		if err != nil {
			return err
		}
		if tag[0] > 3 || (tag[0]&2 != 0 && !d.bcks) {
			return hcLz4z3_recipeErr("block tag %d", tag[0])
		}
		var n uint64
		var rc hcLz4z3Recipe
		if n, err = r.uv(uint64(d.bmax)); err != nil {
			return err
		}
		if tag[0]&1 == 0 {
			var k int
			if rc, k, err = hcLz4z3Unmarshal(r.b[r.i:], lim); err != nil {
				return err
			}
			r.i += k
		}
		if int64(len(content))+int64(n) > int64(lim.MaxDecoded) {
			return hcLz4z3ErrLimit
		}
		p := make([]byte, n)
		if _, err := io.ReadFull(plain, p); err != nil {
			return hcLz4z3_recipeErr("payload ended inside a block: %v", err)
		}
		var blk []byte
		sz := uint32(n)
		start := len(content)
		content = append(content, p...)
		lr.ends = append(lr.ends, len(content))
		if tag[0]&1 != 0 {
			blk, sz = p, uint32(n)|0x80000000
		} else {
			var hist []byte
			if !d.indep {
				hist = content[max(0, start-hcLz4z3_maxOff):start]
			}
			if !d.indep && hcLz4z3_isLinkPred(rc) {
				var sq []hcLz4z3Seq
				if sq, err = lr.seqs(content, int(i), rc); err != nil {
					return err
				}
				if len(sq) > lim.MaxSeqs {
					return hcLz4z3ErrLimit
				}
				blk, err = hcLz4z3BuildH(hist, p, sq)
			} else {
				blk, err = rc.Replay(hist, p, lim)
			}
			if err != nil {
				return err
			}
			sz = uint32(len(blk))
			if len(blk) > d.bmax {
				return hcLz4z3_recipeErr("replayed block of %d > %d", len(blk), d.bmax)
			}
		}
		var hd [4]byte
		binary.LittleEndian.PutUint32(hd[:], sz)
		if err := hcLz4z3_put(w, hd[:]); err != nil {
			return err
		}
		if err := hcLz4z3_put(w, blk); err != nil {
			return err
		}
		if d.bcks {
			c := hcLz4z3XXH32(blk, 0)
			if tag[0]&2 != 0 {
				e, err := r.take(4)
				if err != nil {
					return err
				}
				c = binary.LittleEndian.Uint32(e)
			}
			binary.LittleEndian.PutUint32(hd[:], c)
			if err := hcLz4z3_put(w, hd[:]); err != nil {
				return err
			}
		}
		*total += int64(n)
	}
	if err := hcLz4z3_put(w, []byte{0, 0, 0, 0}); err != nil {
		return err
	}
	ck, err := r.take(1)
	if err != nil {
		return err
	}
	if (ck[0] != 0) != d.ccks || ck[0] > 2 {
		return hcLz4z3_recipeErr("content checksum flag")
	}
	var c uint32
	switch ck[0] {
	case 1:
		c = hcLz4z3XXH32(content, 0)
	case 2:
		e, err := r.take(4)
		if err != nil {
			return err
		}
		c = binary.LittleEndian.Uint32(e)
	}
	if ck[0] != 0 {
		var b [4]byte
		binary.LittleEndian.PutUint32(b[:], c)
		err = hcLz4z3_put(w, b[:])
	}
	return err
}
