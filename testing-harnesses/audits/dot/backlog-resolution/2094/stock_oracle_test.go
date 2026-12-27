package main

import (
	"archive/tar"
	"cmp"
	"crypto/sha256"
	"fmt"
	"io"
	"slices"
	"strings"
)

func pureCPIndexTar2094(it *cpItem, rd io.ReaderAt, r io.Reader) ([]*cpRec, error) {
	cr := &countReader{r: r}
	tr := tar.NewReader(cr)
	var out []*cpRec
	var cur *cpRec
	h := sha256.New()
	buf := make([]byte, 32<<10)
	ordered := true
	start := func() { h.Reset(); h.Write([]byte(corpusSampleV)); ordered = true }
	flush := func() error {
		if cur == nil {
			return nil
		}
		if !ordered {
			slices.SortFunc(cur.parts, func(a, b cpPart) int { return strings.Compare(a.name, b.name) })
			start()
			for i, p := range cur.parts {
				if i > 0 && cur.parts[i-1].name == p.name {
					return cpErr("%s: sample %q has part %q twice", it.Path, cur.key, p.name)
				}
				fmt.Fprintf(h, "%s\n%d\n", p.name, p.n)
				n, err := io.CopyBuffer(h, io.NewSectionReader(rd, p.off, p.n), buf)
				if err != nil || n != p.n {
					return fmt.Errorf("%s: sample %s: %w", it.Path, cur.key, cmp.Or(err, io.ErrUnexpectedEOF))
				}
			}
		}
		h.Sum(cur.id[:0])
		out = append(out, cur)
		cur = nil
		return nil
	}
	for {
		th, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, cpErr("%s is no tar: %v", it.Path, err)
		}
		if th.Typeflag == tar.TypeGNUSparse {
			return nil, errCPStreamSparse
		}
		for k := range th.PAXRecords {
			if strings.HasPrefix(k, "GNU.sparse.") {
				return nil, errCPStreamSparse
			}
		}
		if th.Typeflag != tar.TypeReg && th.Typeflag != tar.TypeRegA || cpMetaName.MatchString(th.Name) {
			continue
		}
		key, ext, ok := cpKey(th.Name)
		if !ok {
			continue
		}
		if cur != nil && cur.key != key {
			if err := flush(); err != nil {
				return nil, err
			}
		}
		if cur == nil {
			cur = &cpRec{key: key, at: it.Path}
			start()
		}
		if len(cur.parts) >= corpusPartsMax {
			return nil, cpErr("%s: sample %q has more than %d parts", it.Path, key, corpusPartsMax)
		}
		if n := len(cur.parts); n > 0 && cur.parts[n-1].name >= ext {
			ordered = false
		}
		at := cr.n
		if th.Size < 0 || at > it.Size || th.Size > it.Size-at {
			return nil, cpErr("%s: %s: %v", it.Path, th.Name, io.ErrUnexpectedEOF)
		}
		var dest io.Writer = io.Discard
		if ordered {
			fmt.Fprintf(h, "%s\n%d\n", ext, th.Size)
			dest = h
		}
		n, err := io.CopyBuffer(dest, tr, buf)
		if err != nil || n != th.Size {
			return nil, cpErr("%s: %s: %v", it.Path, th.Name, cmp.Or(err, io.ErrUnexpectedEOF))
		}
		cur.parts = append(cur.parts, cpPart{ext, it, at, th.Size})
	}
	if err := flush(); err != nil {
		return nil, err
	}
	return out, nil
}
