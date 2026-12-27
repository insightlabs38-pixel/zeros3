package main

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"path"
)

func (s *Store) stockDatasetTree2159(ctx context.Context, id string, catalog []byte, bindings map[string]ComposeSource) (*DatasetTreeResult, error) {
	refs, err := datasetCatalog(catalog)
	if err != nil {
		return nil, err
	}
	if len(refs) == 0 {
		return nil, errors.New("catalog: no references")
	}
	if id == "" {
		id = newUUIDv7()
	}
	defer s.beginOp()()
	xs := s.rootSources()
	transferred := false
	defer func() {
		if !transferred {
			xs.held.close()
		}
	}()
	paths := make(map[string]bool, len(refs))
	for _, r := range refs {
		paths[r.key] = true
	}
	sources := map[string]ComposeSource{}
	result := &DatasetTreeResult{Tree: id, References: len(refs)}
	for _, r := range refs {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		for q := path.Dir(r.key); q != "."; q = path.Dir(q) {
			if paths[q] {
				return nil, fmt.Errorf("catalog: %q is both file and directory", q)
			}
		}
		n := int64(len(r.data))
		if r.url != "" {
			src, ok := sources[r.url]
			if !ok {
				if src, ok = bindings[r.url]; !ok {
					bucket, key, e := parseS3URI(r.url)
					if e != nil {
						return nil, fmt.Errorf("catalog: %q needs an explicit local source binding", r.url)
					}
					src = ComposeSource{Bucket: bucket, Key: key}
				}
				if _, err := xs.open(src); err != nil {
					return nil, fmt.Errorf("catalog: %q: %w", r.url, err)
				}
				sources[r.url] = src
				result.Sources = append(result.Sources, DatasetTreeSource{r.url, src, xs.res[src]})
			}
			in := xs.in[src]
			if r.off < 0 || r.off > in.size {
				return nil, fmt.Errorf("catalog: %q lies outside its source", r.key)
			}
			n = in.size - r.off
			if r.n >= 0 {
				if r.n > n {
					return nil, fmt.Errorf("catalog: %q lies outside its source", r.key)
				}
				n = r.n
			}
		}
		if n > ftMaxFile || n > math.MaxInt64-result.Bytes {
			return nil, fmt.Errorf("catalog: %q exceeds tree size accounting", r.key)
		}
		result.Bytes += n
	}
	t, err := s.fileTreeNewOnly(id)
	if err != nil {
		return nil, err
	}
	defer t.Close()
	t.from = xs
	transferred = true
	for _, r := range refs {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if dir := path.Dir(r.key); dir != "." {
			if err := t.MkdirAll(dir, 0755); err != nil {
				return nil, err
			}
		}
		op := FileTreeOp{Op: "put", Path: r.key, Data: r.data}
		if r.url != "" {
			src := sources[r.url]
			rng := RootRange{From: &src, Offset: r.off}
			if r.n >= 0 {
				n := r.n
				rng.Length = &n
			}
			op = FileTreeOp{Op: "compose", Path: r.key, Ranges: []RootRange{rng}, least: tableChunk}
		} else if len(r.data) == 0 {
			empty := ""
			op.Data = nil
			op.Text = &empty
		}
		if err := t.Apply(&op); err != nil {
			return nil, err
		}
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	root, err := t.Commit()
	if err != nil {
		return nil, err
	}
	result.Generation, result.Commitment = root.Gen, hex.EncodeToString(root.commit[:])
	result.Named, result.Copied = xs.named, xs.copied
	return result, nil
}
