package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"runtime"
	"sync"
	"syscall"
)

func (b *repBuilder) ma414Original(src io.ReaderAt, size int64) (*repObject, error) {
	if b.canon == nil || b.depth != 1 {
		return nil, fmt.Errorf("%w: zip outside a canonical build", errRepUnsupported)
	}
	if err := b.budget.inspect(size); err != nil {
		return nil, err
	}
	ents, cdOff, err := zipEntries(src, size)
	if err != nil {
		return nil, err
	}
	f, err := b.codecTemp()
	if err != nil {
		return nil, err
	}
	keep := false
	defer func() {
		if !keep {
			repRemoveTemp(f)
		}
	}()
	digest := sha256.New()
	pw := bufio.NewWriterSize(io.MultiWriter(f, digest), 1<<20)
	var table []byte
	var segs int64
	var cur, plain int64
	raw := func(to int64) error {
		if to <= cur {
			return nil
		}
		buf := make([]byte, to-cur)
		if err := repReadFullAt(src, buf, cur); err != nil {
			return err
		}
		table = append(binary.AppendUvarint(append(table, zipSegRaw), uint64(len(buf))), buf...)
		segs++
		cur = to
		return nil
	}
	// Layout first (cheap, sequential), then entries analyzed by a few workers in bounded batches.
	type job struct {
		z          zipEntry
		data       int64
		plain      []byte
		skel       []byte
		units      [][]byte
		ok, stored bool
	}
	var hdr [30]byte
	var jobs []*job
	for _, z := range ents {
		if z.lh < cur || z.lh+30 > cdOff {
			return nil, fmt.Errorf("%w: zip entries overlap", errRepUnsupported)
		}
		if err := repReadFullAt(src, hdr[:], z.lh); err != nil {
			return nil, err
		}
		if string(hdr[:4]) != "PK\x03\x04" {
			return nil, fmt.Errorf("%w: zip local header", errRepUnsupported)
		}
		data := z.lh + 30 + int64(binary.LittleEndian.Uint16(hdr[26:])) + int64(binary.LittleEndian.Uint16(hdr[28:]))
		if data+z.csize > cdOff {
			return nil, fmt.Errorf("%w: zip entry data", errRepUnsupported)
		}
		if z.flags&1 != 0 || z.csize == 0 || (z.method != 0 && z.method != 8) || z.method == 0 && z.csize != z.usize {
			continue // left inside the next RAW segment
		}
		jobs = append(jobs, &job{z: z, data: data, stored: z.method == 0})
		cur = data + z.csize
	}
	cur = 0
	workers := min(runtime.GOMAXPROCS(0), 4)
	for lo := 0; lo < len(jobs); {
		hi, batch := lo, int64(0)
		for hi < len(jobs) && (hi == lo || batch+jobs[hi].z.usize < 64<<20 && hi-lo < 256) {
			batch += jobs[hi].z.usize
			hi++
		}
		var wg sync.WaitGroup
		sem := make(chan struct{}, workers)
		var rerr error
		var emu sync.Mutex
		for _, j := range jobs[lo:hi] {
			buf := make([]byte, j.z.csize)
			if err := repReadFullAt(src, buf, j.data); err != nil {
				return nil, err
			}
			if j.stored {
				j.plain, j.ok = buf, true
				continue
			}
			wg.Add(1)
			sem <- struct{}{}
			go func(j *job, buf []byte) {
				defer func() { <-sem; wg.Done() }()
				sink := &zipPlainSink{}
				st, _, err := repIREncodeStream(bytes.NewReader(buf), repIRStreamConfig{Target: 16 << 10, Profile: repIRAutoProfile, Workers: 1}, sink)
				if errors.Is(err, syscall.ENOSPC) {
					emu.Lock()
					rerr = err
					emu.Unlock()
				}
				if err != nil || st.StreamLen != j.z.csize || int64(len(sink.plain)) != j.z.usize || len(sink.units) != st.Units {
					return // not exactly replayable: RAW
				}
				j.plain, j.skel, j.units, j.ok = sink.plain, st.Skeleton, sink.units, true
			}(j, buf)
		}
		wg.Wait()
		if rerr != nil {
			return nil, rerr
		}
		for _, j := range jobs[lo:hi] {
			if !j.ok {
				continue
			}
			if err := raw(j.data); err != nil {
				return nil, err
			}
			if _, err := pw.Write(j.plain); err != nil {
				return nil, err
			}
			if j.stored {
				table = binary.AppendUvarint(append(table, zipSegStored), uint64(j.z.csize))
			} else {
				table = binary.AppendUvarint(append(table, zipSegDeflate), uint64(j.z.usize))
				table = binary.AppendUvarint(table, uint64(j.z.csize))
				table = append(binary.AppendUvarint(table, uint64(len(j.skel))), j.skel...)
				table = binary.AppendUvarint(table, uint64(len(j.units)))
				for _, u := range j.units {
					table = append(binary.AppendUvarint(table, uint64(len(u))), u...)
				}
			}
			segs++
			plain += j.z.usize
			cur = j.data + j.z.csize
			j.plain, j.units = nil, nil
			if len(table) > zipMaxTable {
				return nil, fmt.Errorf("%w: zip table", errRepLimit)
			}
		}
		lo = hi
	}
	if err := raw(size); err != nil {
		return nil, err
	}
	if err := pw.Flush(); err != nil {
		return nil, err
	}
	if plain == 0 {
		return nil, fmt.Errorf("%w: zip without replayable entries", errRepUnsupported)
	}
	members, err := b.codecTable(append(binary.AppendUvarint(nil, uint64(segs)), table...))
	if err != nil {
		return nil, err
	}
	body, ok := b.canonPlain(f, [32]byte(digest.Sum(nil)), plain)
	if !ok {
		return nil, fmt.Errorf("%w: zip plaintext", errRepUnsupported)
	}
	keep = true
	out := &repObject{Kind: repKindZip, Size: size, Members: append(members, body), Recipe: binary.AppendUvarint(nil, uint64(len(members)))}
	return out, nil
}
