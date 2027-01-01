package main

import (
	"bufio"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"unicode/utf8"
)

type projectionLimits struct {
	RecordBytes  int   // bytes before LF, including optional CR
	DecodedBytes int64 // exactly consumed logical stream bytes including separators; zero means not capped
	OutputBytes  int64 // zero means not capped
}
type projectionCounters struct{ Rows, Decoded, Output int64 }

func projectJSONL(ctx context.Context, source io.Reader, dst io.Writer, codec string, keys []string, limit projectionLimits) (projectionCounters, error) {
	var c projectionCounters
	if limit.RecordBytes < 1 || limit.DecodedBytes < 0 || limit.OutputBytes < 0 {
		return c, fmt.Errorf("invalid limits")
	}
	if err := ctx.Err(); err != nil {
		return c, err
	}
	var rd io.Reader = source
	if codec == "gzip" {
		gz, e := gzip.NewReader(source)
		if e != nil {
			return c, e
		}
		defer gz.Close()
		rd = gz
	} else if codec != "none" {
		return c, fmt.Errorf("unknown input codec")
	}
	seen := make(map[string]struct{}, len(keys))
	for _, k := range keys {
		if !utf8.ValidString(k) {
			return c, fmt.Errorf("invalid selector UTF-8")
		}
		if _, ok := seen[k]; ok {
			return c, fmt.Errorf("duplicate selector")
		}
		seen[k] = struct{}{}
	}
	s := newSelector(keys)
	r := bufio.NewReaderSize(rd, min(64<<10, limit.RecordBytes))
	var line []byte
	for {
		if err := ctx.Err(); err != nil {
			return c, err
		}
		b, e := r.ReadSlice('\n')
		if len(b) > 0 {
			if limit.DecodedBytes > 0 && int64(len(b)) > limit.DecodedBytes-c.Decoded {
				return c, fmt.Errorf("decoded budget exceeded")
			}
			c.Decoded += int64(len(b))
			part := b
			if b[len(b)-1] == '\n' {
				part = b[:len(b)-1]
			}
			if len(part) > limit.RecordBytes-len(line) {
				return c, fmt.Errorf("record budget exceeded")
			}
			line = append(line, part...)
		}
		if errors.Is(e, bufio.ErrBufferFull) {
			continue
		}
		if e != nil && e != io.EOF {
			return c, e
		}
		if len(b) == 0 && len(line) == 0 && e == io.EOF {
			break
		}
		if err := ctx.Err(); err != nil {
			return c, err
		}
		q, err := s.selectLine(line)
		if err != nil {
			return c, fmt.Errorf("row %d: %w", c.Rows+1, err)
		}
		if limit.OutputBytes > 0 && int64(len(q)) > limit.OutputBytes-c.Output {
			return c, fmt.Errorf("output budget exceeded")
		}
		n, err := dst.Write(q)
		c.Output += int64(n)
		if err != nil {
			return c, err
		}
		if n != len(q) {
			return c, io.ErrShortWrite
		}
		c.Rows++
		line = line[:0]
		if e == io.EOF {
			break
		}
	}
	return c, nil
}
