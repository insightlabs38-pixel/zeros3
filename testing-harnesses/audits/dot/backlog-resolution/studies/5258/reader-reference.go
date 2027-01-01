package main

import (
	"bytes"
	"compress/bzip2"
	"compress/gzip"
	"compress/zlib"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

type n5Meta struct {
	Dimensions  []int64 `json:"dimensions"`
	Block       []int64 `json:"blockSize"`
	DataType    string  `json:"dataType"`
	Compression struct {
		Type    string `json:"type"`
		UseZlib bool   `json:"useZlib"`
	} `json:"compression"`
}
type n5Source interface {
	Read(path string, max int64) ([]byte, error)
}
type n5Disk string

func (d n5Disk) Read(path string, max int64) ([]byte, error) {
	f, e := os.Open(filepath.Join(string(d), filepath.FromSlash(path)))
	if e != nil {
		return nil, e
	}
	defer f.Close()
	if max < 0 || max == math.MaxInt64 {
		return nil, errors.New("read budget")
	}
	b, e := io.ReadAll(io.LimitReader(f, max+1))
	if e == nil && int64(len(b)) > max {
		return nil, errors.New("read budget")
	}
	return b, e
}

type n5ReadBudget struct {
	Input, Decoded, Output, Chunks int64
	Strict                         bool
}
type n5Receipt struct{ Encoded, Decoded, Chunks, Missing int64 }

func n5Product(a []int64, max int64) (int64, error) {
	n := int64(1)
	for _, x := range a {
		if x < 0 || x > 0 && n > max/x {
			return 0, errors.New("geometry budget")
		}
		n *= x
	}
	return n, nil
}
func n5Width(s string) int64 {
	switch s {
	case "int8", "uint8":
		return 1
	case "int16", "uint16":
		return 2
	case "int32", "uint32", "float32":
		return 4
	case "int64", "uint64", "float64":
		return 8
	}
	return 0
}
func n5Decode(meta n5Meta, p []byte, want int64) ([]byte, error) {
	if want < 0 || want == math.MaxInt64 {
		return nil, errors.New("decode budget")
	}
	var rdr io.Reader
	var c io.Closer
	var input = bytes.NewReader(p)
	switch meta.Compression.Type {
	case "raw":
		if int64(len(p)) != want {
			return nil, errors.New("raw length")
		}
		return p, nil
	case "gzip":
		if meta.Compression.UseZlib {
			r, e := zlib.NewReader(input)
			if e != nil {
				return nil, e
			}
			rdr = r
			c = r
		} else {
			r, e := gzip.NewReader(input)
			if e != nil {
				return nil, e
			}
			r.Multistream(false)
			rdr = r
			c = r
		}
	case "bzip2":
		rdr = bzip2.NewReader(input)
	case "xz", "zstd":
		// External implementation only for portable experiment; native replacement must be exact and bounded.
		var cmd *exec.Cmd
		if meta.Compression.Type == "xz" {
			cmd = exec.Command("xz", "-dc")
		} else {
			cmd = exec.Command("zstd", "-dcq")
		}
		cmd.Stdin = input
		r, e := cmd.StdoutPipe()
		if e != nil {
			return nil, e
		}
		if e = cmd.Start(); e != nil {
			return nil, e
		}
		b, e := io.ReadAll(io.LimitReader(r, want+1))
		if int64(len(b)) > want {
			cmd.Process.Kill()
		}
		we := cmd.Wait()
		if e != nil || we != nil || int64(len(b)) != want {
			return nil, errors.New("external decode length")
		}
		return b, nil
	default:
		return nil, errors.New("unsupported codec")
	}
	if c != nil {
		defer c.Close()
	}
	b, e := io.ReadAll(io.LimitReader(rdr, want+1))
	if e != nil || int64(len(b)) != want || input.Len() != 0 {
		return nil, errors.New("decoded length or framing")
	}
	return b, nil
}
func n5Next(at, lo, hi []int64) bool {
	for i := len(at) - 1; i >= 0; i-- {
		at[i]++
		if at[i] < hi[i] {
			return true
		}
		at[i] = lo[i]
	}
	return false
}
func n5Select(src n5Source, lo, hi []int64, budget n5ReadBudget) (n5Meta, []byte, n5Receipt, error) {
	var m n5Meta
	var receipt n5Receipt
	fail := func(e error) (n5Meta, []byte, n5Receipt, error) { return m, nil, receipt, e }
	raw, e := src.Read("attributes.json", min(budget.Input, 1<<20))
	if e != nil {
		return fail(e)
	}
	budget.Input -= int64(len(raw))
	if e = json.Unmarshal(raw, &m); e != nil {
		return fail(e)
	}
	rank := len(m.Dimensions)
	w := n5Width(m.DataType)
	if rank < 1 || rank > 16 || len(m.Block) != rank || len(lo) != rank || len(hi) != rank || w == 0 || budget.Output < 0 || budget.Decoded < 0 || budget.Input < 0 || budget.Chunks < 0 {
		return fail(errors.New("metadata or query geometry"))
	}
	shape, lgrid, hgrid := make([]int64, rank), make([]int64, rank), make([]int64, rank)
	for i := range rank {
		if m.Dimensions[i] < 0 || m.Block[i] < 1 || lo[i] < 0 || hi[i] < lo[i] || hi[i] > m.Dimensions[i] {
			return fail(errors.New("selection bounds"))
		}
		shape[i] = hi[i] - lo[i]
		lgrid[i] = lo[i] / m.Block[i]
		if shape[i] > 0 {
			hgrid[i] = (hi[i]-1)/m.Block[i] + 1
		}
	}
	n, e := n5Product(shape, budget.Output/w)
	if e != nil {
		return fail(e)
	}
	if n > int64(int(^uint(0)>>1))/w {
		return fail(errors.New("address space"))
	}
	out := make([]byte, n*w)
	if n == 0 {
		return m, out, receipt, nil
	}
	grid := append([]int64(nil), lgrid...)
	for {
		if receipt.Chunks >= budget.Chunks {
			return fail(errors.New("chunk count budget"))
		}
		receipt.Chunks++
		names := make([]string, rank)
		start, clip := make([]int64, rank), make([]int64, rank)
		for i := range rank {
			names[i] = strconv.FormatInt(grid[i], 10)
			start[i] = grid[i] * m.Block[i]
			clip[i] = min(m.Block[i], m.Dimensions[i]-start[i])
		}
		raw, e = src.Read(strings.Join(names, "/"), budget.Input-receipt.Encoded)
		if os.IsNotExist(e) {
			receipt.Missing++
			if budget.Strict {
				return fail(e)
			}
		} else if e != nil {
			return fail(e)
		} else {
			receipt.Encoded += int64(len(raw))
			head := 4 + 4*rank
			if len(raw) < head || binary.BigEndian.Uint16(raw) != 0 || int(binary.BigEndian.Uint16(raw[2:])) != rank {
				return fail(errors.New("numeric mode 0 only"))
			}
			physical := make([]int64, rank)
			for i := range rank {
				physical[i] = int64(binary.BigEndian.Uint32(raw[4+i*4:]))
				if physical[i] < clip[i] || physical[i] > m.Block[i] {
					return fail(errors.New("physical edge geometry"))
				}
			}
			items, e := n5Product(physical, (budget.Decoded-receipt.Decoded)/w)
			if e != nil || items > int64(int(^uint(0)>>1))/w {
				return fail(errors.New("decoded capacity"))
			}
			want := items * w
			data, e := n5Decode(m, raw[head:], want)
			if e != nil {
				return fail(e)
			}
			receipt.Decoded += want
			a, z := make([]int64, rank), make([]int64, rank)
			for i := range rank {
				a[i] = max(lo[i], start[i])
				z[i] = min(hi[i], start[i]+clip[i])
			}
			at := append([]int64(nil), a...)
			for {
				var si, di int64
				for i := rank - 1; i >= 0; i-- {
					si = si*physical[i] + at[i] - start[i]
				}
				for i := range rank {
					di = di*shape[i] + at[i] - lo[i]
				}
				for j := int64(0); j < w; j++ {
					out[di*w+j] = data[si*w+w-1-j]
				}
				if !n5Next(at, a, z) {
					break
				}
			}
		}
		if !n5Next(grid, lgrid, hgrid) {
			break
		}
	}
	return m, out, receipt, nil
}

var _ = fmt.Sprintf
