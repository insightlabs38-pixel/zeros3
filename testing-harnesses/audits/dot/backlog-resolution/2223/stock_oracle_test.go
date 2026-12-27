package main

import (
	"context"
	"encoding/hex"
	"math"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

func (s *Store) stockArrayImport2223(ctx context.Context, dir, tree, at string) (res ArrayCommit, err error) {
	sizes := map[string]int64{}
	var names []string
	nodes := map[string]*arrayNode{}
	err = arrayWalkHost(dir, func(rel string) error {
		if len(names) > 10_000_000 {
			return arrayErr("too many files")
		}
		names = append(names, rel)
		st, err := os.Stat(filepath.Join(dir, filepath.FromSlash(rel)))
		if err != nil {
			return err
		}
		sizes[rel] = st.Size()
		if path.Base(rel) == arrayMetaName {
			b, err := readHostFile(dir, rel)
			if err != nil {
				return err
			}
			n, err := parseArrayNode(path.Dir(rel), b)
			if err != nil {
				return err
			}
			nodes[arrayClean(path.Dir(rel))] = n
		}
		return nil
	})
	if err != nil {
		return res, err
	}
	at = arrayClean(at)
	x := ArrayChange{Tree: tree, Create: tree == "", Path: at}
	if x.Create {
		x.Tree = newUUIDv7()
	}
	res = ArrayCommit{Tree: x.Tree, Path: at}
	defer s.beginOp()()
	var ops []FileTreeOp
	a, err := s.FileTreeApply(x.Tree, FileTreeApplyOptions{Create: x.Create, plan: func(head *FileTreeRoot) (bool, error) {
		if head != nil && head.Gen > 0 {
			rd, err := s.FileTreeOpenReader(x.Tree, head.Gen)
			if err != nil {
				return false, err
			}
			defer rd.Close()
			if _, err := rd.Stat(at); err == nil {
				return false, arrayErr("%q is there already", at)
			}
		}
		slices.Sort(names)
		var total int64
		for _, rel := range names {
			if sizes[rel] < 0 || total > math.MaxInt64-sizes[rel] {
				return false, arrayErr("array import byte total overflow")
			}
			total += sizes[rel]
		}
		var st VolumeCommitStats
		sink := s.newVolSink(total, &st)
		defer sink.abort()
		dirs := map[string]bool{}
		for _, rel := range names {
			if err := ctx.Err(); err != nil {
				return false, err
			}
			b, err := readHostFile(dir, rel)
			if err != nil {
				return false, err
			}
			var cuts []int64
			for d := path.Dir(rel); ; d = path.Dir(d) {
				d = arrayClean(d)
				if n := nodes[d]; n != nil && !n.group {
					key := strings.TrimPrefix(strings.TrimPrefix(rel, d), "/")
					if c, ok := n.cellOf(key); ok && n.opaque == "" && n.chain.ab.shard != nil {
						cuts = arrayShardCuts(n, c, b)
					}
					break
				}
				if d == "" {
					break
				}
			}
			if int64(len(b)) != sizes[rel] {
				return false, arrayErr("source file %s changed size during import", rel)
			}
			name := path.Join(at, rel)
			if d := path.Dir(name); d != "." && !dirs[d] {
				dirs[d] = true
				ops = append(ops, FileTreeOp{Op: "mkdir", Path: d, All: true})
			}
			if len(b) <= arrayInlineData && cuts == nil {
				ops = append(ops, FileTreeOp{Op: "put", Path: name, Data: b})
			} else {
				pieces, err := arrayPieces(b, cuts, func(sum [32]byte, b []byte) error { return sink.put(sum, b, false) })
				if err != nil {
					return false, err
				}
				size := int64(len(b))
				ops = append(ops, FileTreeOp{Op: "put", Path: name, Chunks: pieces, Size: &size})
			}
			res.Files++
			res.FileBytes += int64(len(b))
		}
		if err := sink.flush(); err != nil {
			return false, err
		}
		res.StoredNew = st.BlockBytes
		return false, nil
	}}, func(fn func(n int, op *FileTreeOp) error) error {
		for i := range ops {
			if err := fn(i+1, &ops[i]); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return ArrayCommit{}, err
	}
	res.Status, res.Generation, res.Commitment = a.Status, a.Root.Gen, hex.EncodeToString(a.Root.commit[:])
	return res, nil
}
