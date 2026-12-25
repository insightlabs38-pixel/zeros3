package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"slices"
)

type compose696Span struct {
	lo, hi    int64
	sum       [32]byte
	clen, off uint32
	zero      bool
}

func compose696Mapped(s *Store, ctx context.Context, req ComposeRequest, g VolumeGeometry) (*VolumeRoot, int64, error) {
	defer s.beginOp()()
	held := &composeHeld{s, map[string]*SnapshotView{}, map[string]*VolumeReader{}, map[string]*FileTreeReader{}}
	defer held.close()
	in := make([]*composeInput, len(req.Sources))
	spans := map[*composeInput][]compose696Span{}
	for i := range in {
		x := &req.Sources[i]
		p, res, e := held.open(x)
		if e != nil {
			return nil, 0, e
		}
		in[i] = p
		switch {
		case x.Volume != "":
			r := held.vols[volKey(x.Volume, x.Generation)]
			if r == nil {
				return nil, 0, fmt.Errorf("missing owned source volume")
			}
			end := s.beginRead()
			rows, e := r.view.rows(0, r.root.geo.blocks(r.root.Size))
			end()
			if e != nil {
				return nil, 0, e
			}
			for _, v := range rows {
				lo := int64(v.start) << r.root.geo.blockLog
				hi := min(int64(v.end())<<r.root.geo.blockLog, r.root.Size)
				if v.kind == volData && s.knownPresent(v.sum, int(v.clen)) {
					hi = min(hi, lo+v.bytes())
					spans[p] = append(spans[p], compose696Span{lo, hi, v.sum, v.clen, v.off, false})
				} else if v.kind == volZero {
					spans[p] = append(spans[p], compose696Span{lo: lo, hi: hi, zero: true})
				}
			}
		case x.Bucket != "" && x.Key != "":
			// This local reference restricts itself to a resolved current object and a pinned volume.
			e, err := s.lookupObject(x.Bucket, x.Key)
			if err != nil {
				return nil, 0, err
			}
			if e.manifestUUID != res.Version {
				return nil, 0, fmt.Errorf("object changed during reference")
			}
			man, err := s.readVerifiedManifest(e.manifestUUID, e.manifestSHA256)
			if err != nil {
				return nil, 0, err
			}
			sm, err := newServedManifest(man, e.manifestSHA256)
			if err != nil {
				return nil, 0, err
			}
			for j := range sm.chunkCount() {
				lo, hi := sm.start(j), sm.start(j+1)
				sum := sm.sum(j)
				if s.knownPresent(sum, int(hi-lo)) {
					spans[p] = append(spans[p], compose696Span{lo, hi, sum, uint32(hi - lo), 0, false})
				}
			}
		default:
			return nil, 0, fmt.Errorf("reference supports only current object/volume sources")
		}
	}
	pieces, total, e := composePlan(req.Ranges, in)
	if e != nil {
		return nil, 0, e
	}
	if req.Size != nil && total != *req.Size {
		return nil, 0, fmt.Errorf("size differs")
	}
	w, e := s.volumeCreateWriter(total, g)
	if e != nil {
		return nil, 0, e
	}
	defer w.Close()
	geo := w.view.geo
	bs := geo.block()
	var rows []volRow
	for _, p := range pieces {
		if p.in == nil {
			if p.data == nil {
				b0, b1 := geo.blocks(p.at), uint64(p.at+p.n)>>geo.blockLog
				if b0 < b1 {
					rows = append(rows, volRow{start: b0, n: b1 - b0, kind: volZero})
				}
			}
			continue
		}
		for _, x := range spans[p.in] {
			lo, hi := max(x.lo, p.off), min(x.hi, p.off+p.n)
			if lo >= hi {
				continue
			}
			b0, b1 := geo.blocks(p.at+lo-p.off), uint64(p.at+hi-p.off)>>geo.blockLog
			if b0 >= b1 {
				continue
			}
			r := volRow{start: b0, n: b1 - b0, kind: volZero}
			if !x.zero {
				at := int64(x.off) + (int64(b0)*bs - p.at + p.off - x.lo)
				if at < 0 || at+int64(r.n)*bs > int64(x.clen) {
					continue
				}
				r.kind, r.sum, r.clen, r.off, r.log = volData, x.sum, x.clen, uint32(at), geo.blockLog
			}
			rows = append(rows, r)
		}
	}
	slices.SortFunc(rows, func(a, b volRow) int {
		if a.start < b.start {
			return -1
		}
		if a.start > b.start {
			return 1
		}
		return 0
	})
	rd := &composeReader{ctx: ctx, pieces: pieces}
	defer rd.close()
	h := sha256.New()
	buf := make([]byte, 1<<20)
	var at, mapped int64
	copyGap := func(end int64) error {
		if end < at {
			return fmt.Errorf("overlapping map")
		}
		for at < end {
			k := min(end-at, int64(len(buf)))
			p := buf[:k]
			if _, e := io.ReadFull(rd, p); e != nil {
				return e
			}
			h.Write(p)
			if _, e = w.WriteAt(p, at); e != nil {
				return e
			}
			at += k
		}
		return nil
	}
	for _, r := range rows {
		start, end := int64(r.start)*bs, int64(r.end())*bs
		if e = copyGap(start); e != nil {
			return nil, mapped, e
		}
		// Full independent source bytes proof, in the same incoming flat digest pass.
		var source []byte
		if r.kind == volData {
			source, e = s.casRead(r.sum)
			if e != nil || len(source) != int(r.clen) {
				return nil, mapped, fmt.Errorf("mapped source unavailable: %w", e)
			}
		}
		for pos := int64(0); at < end; {
			n := min(end-at, int64(len(buf)))
			p := buf[:n]
			if _, e = io.ReadFull(rd, p); e != nil {
				return nil, mapped, e
			}
			h.Write(p)
			if r.kind == volData {
				if !bytes.Equal(p, source[int64(r.off)+pos:int64(r.off)+pos+n]) {
					return nil, mapped, fmt.Errorf("mapped source mismatch")
				}
			} else if !volIsZero(p) {
				return nil, mapped, fmt.Errorf("zero range mismatch")
			}
			at += n
			pos += n
		}
		w.mu.Lock()
		e = w.splice(r)
		w.mu.Unlock()
		if e != nil {
			return nil, mapped, e
		}
		mapped += end - start
	}
	if e = copyGap(total); e != nil {
		return nil, mapped, e
	}
	if req.SHA256 != "" && hex.EncodeToString(h.Sum(nil)) != req.SHA256 {
		return nil, mapped, fmt.Errorf("flat SHA differs")
	}
	root, e := w.Commit()
	return root, mapped, e
}
