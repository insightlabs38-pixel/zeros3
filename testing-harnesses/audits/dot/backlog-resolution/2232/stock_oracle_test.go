package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"math"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

func (s *Store) arrayImportPolicy2232(ctx context.Context, dir, tree, at string, threshold int64) (res ArrayCommit, err error) {
	sizes := map[string]int64{}
	meta := map[string][32]byte{}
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
			meta[rel] = sha256.Sum256(b)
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
		scratch := make([]byte, cdcMaxChunkSize)
		for _, rel := range names {
			if err := ctx.Err(); err != nil {
				return false, err
			}

			name := path.Join(at, rel)
			if d := path.Dir(name); d != "." && !dirs[d] {
				dirs[d] = true
				ops = append(ops, FileTreeOp{Op: "mkdir", Path: d, All: true})
			}
			nbytes := sizes[rel]
			err := func() error {
				f, err := os.Open(filepath.Join(dir, filepath.FromSlash(rel)))
				if err != nil {
					return err
				}
				defer f.Close()
				before, err := f.Stat()
				if err != nil {
					return err
				}
				if !before.Mode().IsRegular() || before.Size() != nbytes {
					return arrayErr("source file %s changed during import", rel)
				}

				var body []byte
				if nbytes <= max(int64(arrayInlineData), threshold) {
					body = make([]byte, nbytes)
					if _, err := io.ReadFull(io.NewSectionReader(f, 0, nbytes), body); err != nil {
						return err
					}
				}
				var cuts []int64
				for d := path.Dir(rel); ; d = path.Dir(d) {
					d = arrayClean(d)
					if n := nodes[d]; n != nil && !n.group {
						key := strings.TrimPrefix(strings.TrimPrefix(rel, d), "/")
						if c, ok := n.cellOf(key); ok && n.opaque == "" && n.chain.ab.shard != nil {
							if body != nil {
								cuts = arrayShardCuts(n, c, body)
							} else {
								cuts = arrayHostImportCuts(n, c, &arrayHostImportSource{f: f, n: nbytes})
							}
						}
						break
					}
					if d == "" {
						break
					}
				}
				if want, ok := meta[rel]; ok {
					if body != nil {
						if sha256.Sum256(body) != want {
							return arrayErr("array metadata %s changed during import", rel)
						}
					} else {
						h := sha256.New()
						n, err := io.Copy(h, io.NewSectionReader(f, 0, nbytes))
						if err != nil {
							return err
						}
						if n != nbytes || [32]byte(h.Sum(nil)) != want {
							return arrayErr("array metadata %s changed during import", rel)
						}
					}
				}
				if nbytes <= arrayInlineData && cuts == nil {
					ops = append(ops, FileTreeOp{Op: "put", Path: name, Data: body})
				} else {
					put := func(sum [32]byte, b []byte) error { return sink.put(sum, b, false) }
					var pieces []FileTreePiece
					var err error
					if body != nil {
						pieces, err = arrayPieces(body, cuts, put)
					} else {
						pieces, err = arrayHostImportPieces(f, nbytes, cuts, scratch, put)
					}
					if err != nil {
						return err
					}
					size := nbytes
					ops = append(ops, FileTreeOp{Op: "put", Path: name, Chunks: pieces, Size: &size})
				}

				after, err := f.Stat()
				if err != nil {
					return err
				}
				if after.Size() != before.Size() || !after.ModTime().Equal(before.ModTime()) {
					return arrayErr("source file %s changed while reading", rel)
				}
				return nil
			}()
			if err != nil {
				return false, err
			}

			res.Files++
			res.FileBytes += nbytes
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
