package main

import (
	"bytes"
	"encoding/binary"
)

func stockLZ4AnalyzeFrames1882(data []byte, lim hcLz4z3Limits) (plain, recipe []byte, st hcLz4z3FrameStats, err error) {
	lim = lim.norm()
	var pb bytes.Buffer
	var rb []byte
	pos := 0
	for pos+4 <= len(data) {
		magic := binary.LittleEndian.Uint32(data[pos:])
		if magic&^0xF == hcLz4z3_magicSkip {
			if pos+8 > len(data) {
				break
			}
			n := int(binary.LittleEndian.Uint32(data[pos+4:]))
			if n < 0 || n > len(data)-pos-8 {
				return nil, nil, st, hcLz4z3_corrupt("skippable frame of %d bytes", n)
			}
			rb = append(rb, 2)
			rb = binary.AppendUvarint(rb, uint64(8+n))
			rb = append(rb, data[pos:pos+8+n]...)
			pos += 8 + n
			st.Skippable++
			continue
		}
		if magic != hcLz4z3_magicFrame {
			break
		}
		fr, np, e := stockLZ4AnalyzeFrame1882(data, pos, &pb, lim, &st)
		if e != nil {
			return nil, nil, st, e
		}
		rb = append(rb, 1)
		rb = append(rb, fr...)
		pos = np
		st.Frames++
	}
	rb = append(rb, 0)
	rb = binary.AppendUvarint(rb, uint64(len(data)-pos))
	rb = append(rb, data[pos:]...)
	st.TailBytes = len(data) - pos
	st.RecipeBytes = len(rb)
	return pb.Bytes(), rb, st, nil
}

func stockLZ4AnalyzeFrame1882(data []byte, pos int, pb *bytes.Buffer, lim hcLz4z3Limits, st *hcLz4z3FrameStats) ([]byte, int, error) {
	d, err := hcLz4z3_parseDescriptor(data[pos:])
	if err != nil {
		return nil, 0, err
	}
	hdr := data[pos : pos+d.hl]
	st.HeaderBytes += d.hl
	pos += d.hl
	fr := binary.AppendUvarint(nil, uint64(d.hl))
	fr = append(fr, hdr...)
	if !d.indep {
		st.Linked++
	}
	var content []byte // this frame's payload so far
	var blocks []byte
	var la hcLz4z3_linkAnalysis
	nblocks := 0
	for {
		if pos+4 > len(data) {
			return nil, 0, hcLz4z3_corrupt("truncated block size")
		}
		w := binary.LittleEndian.Uint32(data[pos:])
		pos += 4
		if w == 0 {
			break
		}
		raw := w&0x80000000 != 0
		sz := int(w & 0x7FFFFFFF)
		if sz > d.bmax || sz > len(data)-pos {
			return nil, 0, hcLz4z3_corrupt("block of %d bytes (max %d, remaining %d)", sz, d.bmax, len(data)-pos)
		}
		if nblocks >= lim.MaxBlocks {
			return nil, 0, hcLz4z3ErrLimit
		}
		nblocks++
		blk := data[pos : pos+sz]
		pos += sz
		var ext []byte
		if d.bcks {
			if pos+4 > len(data) {
				return nil, 0, hcLz4z3_corrupt("truncated block checksum")
			}
			if c := binary.LittleEndian.Uint32(data[pos:]); c != hcLz4z3XXH32(blk, 0) {
				ext = data[pos : pos+4]
			}
			pos += 4
		}
		tag := byte(0)
		if raw {
			tag = 1
		}
		if ext != nil {
			tag |= 2
		}
		var payload []byte
		var lseqs []hcLz4z3Seq
		blocks = append(blocks, tag)
		if raw {
			payload = blk
			blocks = binary.AppendUvarint(blocks, uint64(sz))
			st.Stored++
		} else {
			var hist []byte
			if !d.indep {
				hist = content
				if len(hist) > hcLz4z3_maxOff {
					hist = hist[len(hist)-hcLz4z3_maxOff:]
				}
			}
			p, seqs, err := hcLz4z3DecodeH(blk, hist, -1, lim)
			if err != nil {
				return nil, 0, err
			}
			if len(p) > d.bmax {
				return nil, 0, hcLz4z3_corrupt("block decodes to %d > %d", len(p), d.bmax)
			}
			payload = p
			if !d.indep {
				if rep, e := hcLz4z3BuildH(hist, p, seqs); e != nil || !bytes.Equal(rep, blk) {
					return nil, 0, hcLz4z3_recipeErr("sequences do not reproduce the block (%v)", e)
				}
				lseqs = seqs
			} else {
				rc := hcLz4z3Analyze(p, seqs, true)
				st.count(rc, len(seqs))
				if rep, e := rc.Replay(nil, p, lim); e != nil || !bytes.Equal(rep, blk) {
					return nil, 0, hcLz4z3_recipeErr("recipe does not reproduce the block (%v)", e)
				}
				blocks = binary.AppendUvarint(blocks, uint64(len(p)))
				blocks = append(blocks, rc.Marshal()...)
			}
		}
		st.Blocks++
		if len(content)+len(payload) > lim.MaxDecoded {
			return nil, 0, hcLz4z3ErrLimit
		}
		content = append(content, payload...)
		if d.indep {
			blocks = append(blocks, ext...)
		} else { // linked frames are emitted once the profile is chosen
			blocks = blocks[:0]
			la.block(content, len(payload), lseqs, tag, ext)
		}
		pb.Write(payload)
	}
	if !d.indep {
		blocks = la.emit(st)
	}
	fr = binary.AppendUvarint(fr, uint64(nblocks))
	fr = append(fr, blocks...)
	if !d.ccks {
		fr = append(fr, 0)
	} else {
		if pos+4 > len(data) {
			return nil, 0, hcLz4z3_corrupt("truncated content checksum")
		}
		if got := binary.LittleEndian.Uint32(data[pos:]); got == hcLz4z3XXH32(content, 0) {
			fr = append(fr, 1)
		} else {
			fr = append(append(fr, 2), data[pos:pos+4]...)
		}
		pos += 4
	}
	if d.csize && binary.LittleEndian.Uint64(hdr[6:]) != uint64(len(content)) {
		// the declared content size is part of the verbatim header; a mismatch is the producer's
		// fact, not an error: the header bytes are reproduced as stored.
		_ = 0
	}
	return fr, pos, nil
}
