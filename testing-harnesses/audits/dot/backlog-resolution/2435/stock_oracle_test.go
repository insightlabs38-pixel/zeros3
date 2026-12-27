package main

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
)

func stockProtMendInPlace2435(r *protReader, path string, lock func() (func(), error)) (int, int64, error) {
	for j := range r.g.k {
		if r.sums[j] == nil && r.g.colBytes(j) > 0 {
			return 0, 0, errProtNotInPlace
		}
	}
	f, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		if os.IsNotExist(err) {
			return 0, 0, err
		}
		return 0, 0, fmt.Errorf("%w: %v", errProtNotInPlace, err)
	}
	defer f.Close()
	if fi, err := f.Stat(); err != nil || fi.Size() > r.g.size {
		return 0, 0, cmp.Or(err, errProtNotInPlace) // more than the pack: rare, and staged
	}
	v := &stockProtFixView2435{f: f, r: r, good: map[[2]int]bool{}, fix: map[[2]int][]byte{}}
	entries, sum, err := readPackLayout(v, r.g.size)
	if err == nil && hex.EncodeToString(sum[:]) != r.id {
		err = errProtDamaged
	}
	if err == nil {
		proof, buf := newPackBodyProof(r.id, entries), make([]byte, 1<<20)
		for off := int64(0); off < r.g.size-packFooterSize && err == nil; off += int64(len(buf)) {
			b := buf[:min(int64(len(buf)), r.g.size-packFooterSize-off)]
			if _, err = v.ReadAt(b, off); err == nil {
				proof.Write(b)
				if r.pace != nil {
					err = r.pace()
				}
			}
		}
		if err == nil && !proof.ok() {
			err = errProtDamaged
		}
	}
	if err != nil {
		if errors.Is(err, errProtNotInPlace) {
			return 0, 0, err
		}
		return 0, 0, fmt.Errorf("protect: the pack with its rebuilt slices does not verify: %w", err)
	}
	fi, err := f.Stat()
	if err != nil {
		return 0, 0, err
	}
	if len(v.fix) == 0 {
		return 0, 0, nil // sound now: what failed was a read
	}
	fireTestHook(hookMendPackProven)
	unlock, err := lock()
	if err != nil {
		return 0, 0, err
	}
	defer unlock()
	if now, err := os.Stat(path); err != nil || !os.SameFile(now, fi) {
		return 0, 0, cmp.Or(err, errHealGone) // replaced or retired since it was read
	}
	slots := slices.SortedFunc(maps.Keys(v.fix), func(a, b [2]int) int { return cmp.Or(cmp.Compare(a[0], b[0]), cmp.Compare(a[1], b[1])) })
	fireTestHook(hookMendPackBeforeWrite)
	var written int64
	for _, at := range slots {
		lo, _ := r.g.span(at[0], at[1])
		if _, err := f.WriteAt(v.fix[at], int64(at[0])*r.g.colLen()+lo); err != nil {
			return 0, written, fmt.Errorf("%w: writing a repaired slice: %v", errProtNotInPlace, err)
		}
		written += int64(len(v.fix[at]))
		fireTestHook(hookMendPackWritten)
	}
	if err := f.Sync(); err != nil {
		return 0, written, fmt.Errorf("%w: syncing the repaired pack: %v", errProtNotInPlace, err)
	}
	b := make([]byte, r.g.slice)
	for _, at := range slots {
		lo, hi := r.g.span(at[0], at[1])
		if _, err := f.ReadAt(b[:hi-lo], int64(at[0])*r.g.colLen()+lo); err != nil || sha256.Sum256(b[:hi-lo]) != r.sums[at[0]][at[1]] {
			return 0, written, fmt.Errorf("%w: a repaired slice does not read back (%v)", errProtNotInPlace, err)
		}
	}
	r.rebuilt += written
	return len(slots), written, nil
}

// stockProtFixView2435 reads a pack file as it is with the slices that fail their digests replaced by r's: what
// protMendInPlace proves before it writes. Each slice of the file is checked once.
type stockProtFixView2435 struct {
	f     *os.File
	r     *protReader
	good  map[[2]int]bool
	fix   map[[2]int][]byte
	bytes int64 // in fix
	buf   []byte
}

func (v *stockProtFixView2435) ReadAt(p []byte, off int64) (int, error) {
	g := v.r.g
	n := 0
	for n < len(p) {
		pos := off + int64(n)
		if pos >= g.size {
			return n, io.EOF
		}
		j, in := int(pos/g.colLen()), pos%g.colLen()
		at := [2]int{j, int(in / g.slice)}
		lo, hi := g.span(j, at[1])
		base := int64(j)*g.colLen() + lo
		k := min(int64(len(p)-n), base+hi-lo-pos)
		if b, ok := v.fix[at]; ok {
			n += copy(p[n:n+int(k)], b[pos-base:])
			continue
		}
		if !v.good[at] {
			if v.buf == nil {
				v.buf = make([]byte, g.slice)
			}
			b := v.buf[:hi-lo]
			_, err := v.f.ReadAt(b, base)
			if err == nil && sha256.Sum256(b) == v.r.sums[j][at[1]] {
				v.good[at] = true
				n += copy(p[n:n+int(k)], b[pos-base:])
				continue
			}
			got, rerr := v.r.row(at[1], []int{j})
			if rerr != nil {
				return n, rerr
			}
			if v.bytes += int64(len(got[j])); v.bytes > protInPlaceMax {
				return n, errProtNotInPlace
			}
			v.fix[at] = got[j]
			continue
		}
		if _, err := v.f.ReadAt(p[n:n+int(k)], pos); err != nil {
			return n, err
		}
		n += int(k)
	}
	return n, nil
}
