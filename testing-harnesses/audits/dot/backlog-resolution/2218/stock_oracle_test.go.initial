package main

import (
	"context"
	"path"
	"strings"
)

func (s *Store) stockArrayImport2218(ctx context.Context, dir, tree, at string) (res ArrayCommit, err error) {
	files := map[string][]byte{}
	var names []string
	nodes := map[string]*arrayNode{}
	err = arrayWalkHost(dir, func(rel string) error {
		if len(names) > 10_000_000 {
			return arrayErr("too many files")
		}
		names = append(names, rel)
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
			files[rel] = b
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
		p := &arrayPlan{s: s, files: &arrayFiles{}, res: &res}
		if head != nil && head.Gen > 0 {
			rd, err := s.FileTreeOpenReader(x.Tree, head.Gen)
			if err != nil {
				return false, err
			}
			defer rd.Close()
			if _, err := rd.Stat(at); err == nil {
				return false, arrayErr("%q is there already", at)
			}
			p.files.rd = rd
		}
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
			p.files.put(path.Join(at, rel), b, cuts)
			p.res.Files++
			p.res.FileBytes += int64(len(b))
		}
		var err error
		ops, err = p.ops()
		return false, err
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
