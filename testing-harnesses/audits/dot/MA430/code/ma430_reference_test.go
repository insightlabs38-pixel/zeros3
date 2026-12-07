package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"sort"
)

func ma430ReferenceRead(c *repCall, off, n int64, w io.Writer) error {
	p, err := parseBitPatchLayout(c.Rep)
	if err != nil {
		return err
	}
	if off < 0 || n < 0 || off > c.Rep.Size || n > c.Rep.Size-off {
		return errBitPatch
	}
	sourceCount := len(p.sourceEnd)
	sourceSize := p.sourceEnd[sourceCount-1]
	cache := make([][]byte, sourceCount)
	load := func(at, need int) ([]byte, error) {
		i := sort.SearchInts(p.sourceEnd, at+1)
		var joined []byte
		for need > 0 && i < sourceCount {
			start := 0
			if i > 0 {
				start = p.sourceEnd[i-1]
			}
			m := &c.Rep.Members[i]
			data := cache[i]
			if data == nil {
				if err := c.decodeWork().reserveBytes(m.Size); err != nil {
					return nil, err
				}
				loaded, err := c.getExact(m.SHA, m.Size)
				if err != nil {
					return nil, err
				}
				cache[i] = loaded
				data = loaded
			}
			take := min(need, p.sourceEnd[i]-at)
			portion := data[at-start : at-start+take]
			if len(joined) == 0 && take == need {
				return portion, nil
			}
			joined = append(joined, portion...)
			at += take
			need -= take
			i++
		}
		if need != 0 {
			return nil, errBitPatch
		}
		return joined, nil
	}
	position := int(off)
	end := position + int(n)
	hashes := c.Rep.Recipe[len(c.Rep.Recipe)-p.frames*sha256.Size:]
	for position < end {
		i := position / bitPatchFrameSize
		first := i * bitPatchFrameSize
		full := min(bitPatchFrameSize, int(c.Rep.Size)-first)
		m := &c.Rep.Members[sourceCount+i]
		if err := c.decodeWork().step(1); err != nil {
			return err
		}
		program, err := c.getExact(m.SHA, m.Size)
		if err != nil {
			return err
		}
		raw, err := bitPatchApplyFrame(program, full, sourceSize, load)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(raw)
		if !bytes.Equal(sum[:], hashes[i*sha256.Size:(i+1)*sha256.Size]) {
			return fmt.Errorf("%w: bit-patch frame %d", errRepMismatch, i)
		}
		stop := min(first+full, end)
		written, err := w.Write(raw[position-first : stop-first])
		if err != nil {
			return err
		}
		if written != stop-position {
			return io.ErrShortWrite
		}
		position = stop
	}
	return nil
}
