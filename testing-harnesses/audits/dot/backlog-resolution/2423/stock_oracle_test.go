package main

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"runtime"
	"slices"
	"strings"
)

func planArchiveMedia2423(s, bases *Store, roots []archiveRoot, fixed bool, codec uint8, workers int, hold, baseHold *archivePinned, pinned func(), membership map[[32]byte]uint64) (p *archivePlanner, err error) {
	p = &archivePlanner{s: s, bases: bases, num: map[[32]byte]int64{}, metaNum: map[[32]byte]uint32{}, files: map[string]archiveFileRef{}, names: map[string]string{}, groups: map[string]uint32{},
		records: newArchiveSpool(codec, workers, archiveBlockBytes/4), catalog: newArchiveSpool(codec, workers, archiveBlockBytes),
		hdr: archiveHeader{Format: archiveFormat, Version: archiveVersion, Features: []string{}, Hash: "sha256", Bases: []string{}}}
	defer p.records.wg.Wait()
	defer p.catalog.wg.Wait()
	if s.bundles == nil && s.authMay() && codec != archDiscard {
		p.virtual = map[[32]byte]authVLoc{}
	}
	if bases != nil {
		for _, a := range bases.bundles.archives {
			p.hdr.Bases = append(p.hdr.Bases, hex.EncodeToString(a.id[:]))
		}
		if slices.Sort(p.hdr.Bases); len(p.hdr.Bases) == 0 || len(p.hdr.Bases) > 255 {
			return nil, errors.New("archive: a base must be an archive, and there can be at most 255")
		}
		for _, a := range bases.bundles.archives {
			p.baseNum = append(p.baseNum, uint8(slices.Index(p.hdr.Bases, hex.EncodeToString(a.id[:]))+1))
		}
	}
	roots = slices.Clone(roots)
	for i := range roots {
		r := roots[i].key()
		if r.Created, err = hold.open(s, &r); err != nil {
			return nil, err
		}
		if fixed {
			r.Base = roots[i].Base
		}
		roots[i] = r
	}
	if !fixed {
		slices.SortFunc(roots, func(a, b archiveRoot) int {
			c := strings.Compare(a.Kind, b.Kind)
			if c == 0 && (a.Kind == "snapshot" || a.Kind == "history") {
				c = a.Created.Compare(b.Created)
			}
			return cmp.Or(c, strings.Compare(a.ID, b.ID), cmp.Compare(a.Generation, b.Generation))
		})
		roots = slices.CompactFunc(roots, func(a, b archiveRoot) bool { return a.key() == b.key() })
	}
	if len(roots) == 0 {
		return nil, errors.New("archive: no roots: name a snapshot, volume or tree")
	}
	if pinned != nil {
		pinned()
	}
	p.quiet = true
	if err := p.roots(roots, fixed, hold, baseHold); err != nil {
		return nil, err
	}
	p.number()
	if membership != nil {
		slices.SortStableFunc(p.data, func(a, b archiveRec) int {
			ma, mb := membership[a.sum], membership[b.sum]
			return cmp.Compare(ma, mb)
		})
		for i, r := range p.data {
			p.num[r.sum] = int64(i)
		}
	}
	if err := p.roots(roots, true, hold, baseHold); err != nil {
		return nil, err
	}
	if p.err != nil {
		return nil, p.err
	}
	if uint64(len(p.data)+len(p.meta)) > archiveMaxRecords || len(p.ext) > archiveMaxRecords {
		return nil, errors.New("archive: too many records")
	}
	for i := range roots {
		if roots[i].Record != nil {
			*roots[i].Record += uint64(len(p.data))
		}
	}
	p.hdr.Roots, p.hdr.Records, p.hdr.External = roots, uint64(len(p.data)+len(p.meta)), uint64(len(p.ext))
	for _, l := range [][]archiveRec{p.data, p.meta} {
		for i := range l {
			p.hdr.Bytes += int64(l[i].n)
		}
	}
	return p, nil
}

func writeArchiveMedia2423(s, bases *Store, roots []archiveRoot, w io.Writer, opt archiveOptions, membership map[[32]byte]uint64) (st ArchiveStats, err error) {
	hold, baseHold := newArchivePinned(), newArchivePinned()
	defer hold.close()
	defer baseHold.close()
	workers := max(1, cmp.Or(opt.workers, min(runtime.GOMAXPROCS(0), bundleExportMaxWorkers)))
	if opt.plan {
		opt.codec = archDiscard
	}
	p, err := planArchiveMedia2423(s, bases, roots, false, opt.codec, workers, hold, baseHold, opt.pinned, membership)
	if err != nil {
		return st, err
	}
	if opt.plan {
		st = ArchiveStats{Status: "planned", Bases: p.hdr.Bases, Roots: p.hdr.Roots, Records: p.hdr.Records, External: p.hdr.External}
		for i := range p.data {
			st.ContentBytes += int64(p.data[i].n)
		}
		st.MetadataBytes = p.hdr.Bytes - st.ContentBytes
		return st, nil
	}
	aw := newArchiveWriter(w)
	plain := func(typ uint8, data []byte) error {
		n := int64(len(data))
		return aw.member(archiveRow{typ: typ, stored: n, raw: n, sha: sha256.Sum256(data)}, data)
	}
	head, err := json.MarshalIndent(p.hdr, "", " ")
	if err != nil {
		return st, err
	}
	for _, m := range []struct {
		typ  uint8
		data []byte
	}{{archMemberText, []byte(archiveReadme)}, {archMemberText, []byte(archiveReader)}, {archMemberHeader, append(head, '\n')}, {archMemberRecords, p.recordList()}} {
		if err := plain(m.typ, m.data); err != nil {
			return st, err
		}
	}
	for _, b := range p.catalog.finish() {
		b.typ = archMemberCatalog
		if err := aw.member(b.archiveRow, b.data); err != nil {
			return st, err
		}
		b.data = nil
	}
	block := func(b *archiveBlock) error {
		b.typ = archMemberBlock
		return aw.member(b.archiveRow, b.data)
	}
	for _, b := range p.records.finish() {
		b.first += uint64(len(p.data))
		if err := block(b); err != nil {
			return st, err
		}
		b.data = nil
	}
	st = ArchiveStats{Status: "written", Bases: p.hdr.Bases, Roots: p.hdr.Roots, Records: p.hdr.Records, External: p.hdr.External}
	var cuts []int // the first record of each data block, and the end
	for i, size := 0, 0; i < len(p.data); i++ {
		if n := int(p.data[i].n); len(cuts) == 0 || size+n > archiveBlockBytes {
			cuts, size = append(cuts, i), n
		} else {
			size += n
		}
		st.ContentBytes += int64(p.data[i].n)
	}
	st.MetadataBytes = p.hdr.Bytes - st.ContentBytes
	cuts = append(cuts, len(p.data))
	handles := make([]packHandles, workers)
	bufs := make([][]byte, workers)
	defer func() {
		for i := range handles {
			handles[i].close()
		}
	}()
	err = archiveOrdered(max(0, len(cuts)-1), workers, 2*workers, func(w, i int) (*archiveBlock, error) {
		handles[w].scratch = true
		raw := bufs[w][:0]
		for _, r := range p.data[cuts[i]:cuts[i+1]] {
			done := s.beginRead()
			var data []byte
			var err error
			if loc, ok := p.virtual[r.sum]; !ok {
				data, _, err = s.casReadOrVirtualH(r.sum, &handles[w])
			} else if data, err = s.casReadH(r.sum, nil, &handles[w]); err != nil { // not by the index of what is live: it changes with every write
				data, _, err = s.casReadVirtualAt(r.sum, loc, err)
			}
			raw = append(raw, data...)
			done()
			if err != nil {
				return nil, fmt.Errorf("archive: chunk %x: %w", r.sum, err)
			}
			if len(data) != int(r.n) {
				return nil, archErr("chunk %x is %d bytes in the store but %d in its root", r.sum, len(data), r.n)
			}
		}
		bufs[w] = raw
		b := encodeArchiveBlock(raw, opt.codec)
		b.first, b.count = uint64(cuts[i]), uint32(cuts[i+1]-cuts[i])
		return &b, nil
	}, func(_ int, b *archiveBlock) error {
		st.StoredContent += b.stored
		return block(b)
	})
	if err != nil {
		return st, err
	}
	id, err := aw.finish()
	if err != nil {
		return st, err
	}
	st.ID, st.ArchiveBytes, st.StoredOther = hex.EncodeToString(id[:]), aw.cw.n, aw.cw.n-st.StoredContent
	return st, nil
}
