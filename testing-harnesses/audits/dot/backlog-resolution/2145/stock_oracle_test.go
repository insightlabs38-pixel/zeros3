package main

import (
	"cmp"
	"context"
	"encoding/hex"
	"encoding/json"
	"slices"
)

func (p *arrayPlan) stockLayout2145(a *arrayNode, l *ArrayLayout) error {
	chunk := a.chunk
	if l.Chunks != nil {
		chunk = l.Chunks
	}
	if len(chunk) != len(a.shape) {
		return arrayErr("chunks have %d axes, the array %d", len(chunk), len(a.shape))
	}
	unitCodecs := l.Codecs
	if len(unitCodecs) == 0 {
		b, _ := json.Marshal(a.unitChain().jsonOf())
		unitCodecs = b
	}
	inner := l.Inner
	if inner == nil && !l.Unshard && a.chain.ab.shard != nil {
		inner = a.chain.ab.shard.inner
	}
	var codecs any
	if inner != nil {
		var c []any
		if err := json.Unmarshal(unitCodecs, &c); err != nil {
			return arrayErr("codecs: %v", err)
		}
		index := []any{map[string]any{"name": "bytes", "configuration": map[string]any{"endian": "little"}}, map[string]any{"name": "crc32c"}}
		atStart := false
		if sh := a.chain.ab.shard; sh != nil {
			index, atStart = sh.index.jsonOf(), sh.atStart
		}
		if l.IndexAtStart != nil {
			atStart = *l.IndexAtStart
		}
		codecs = []any{map[string]any{"name": "sharding_indexed", "configuration": map[string]any{"chunk_shape": inner, "codecs": c,
			"index_codecs": index, "index_location": map[bool]string{true: "start", false: "end"}[atStart]}}}
	} else {
		codecs = json.RawMessage(unitCodecs)
	}
	doc := map[string]any{}
	for k, v := range a.doc {
		doc[k] = v
	}
	doc["chunk_grid"] = map[string]any{"name": "regular", "configuration": map[string]any{"chunk_shape": chunk}}
	doc["codecs"] = codecs
	if l.Shape != nil {
		if len(l.Shape) != len(a.shape) {
			return arrayErr("the new shape has %d axes, the array %d", len(l.Shape), len(a.shape))
		}
		doc["shape"] = l.Shape
	}
	meta, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return err
	}
	b, err := arrayNewMeta(a.path, meta)
	if err != nil {
		return err
	}
	src := &arrayFiles{rd: p.files.rd, dec: &arrayDecoded{m: map[string][]byte{}}}
	old, err := src.cells(a)
	if err != nil {
		return err
	}
	srcUnit, srcChain := a.unitShape(), a.unitChain()
	same := slices.Equal(srcUnit, b.unitShape()) && srcChain.sameBytes(b.unitChain())
	written := map[string]bool{}
	whole := arraySel{make([]int64, len(b.shape)), slices.Repeat([]int64{1}, len(b.shape)), b.shape}
	p.files.setNode(b)
	err = b.cellsOf(whole, func(c []int64) error {
		written[b.fileOf(c)] = true
		return p.editCellFrom(b, c, true, func(at []int64, _ func() ([]byte, error)) (arrayUnit, error) {
			inside := true // what the unit holds of the new shape lay inside the old one, so its other cells may be anything
			for i := range at {
				inside = inside && min(at[i]+srcUnit[i], b.shape[i]) <= a.shape[i]
			}
			if same && inside && arrayAligned(at, srcUnit, a) {
				raw, err := src.unitRaw(a, at)
				if raw != nil {
					p.res.Kept++
				}
				return arrayUnit{raw: raw}, err
			}
			box := arrayBox{at, make([]int64, len(at))}
			unit := b.unitShape()
			for i := range at {
				box.hi[i] = max(at[i], min(at[i]+unit[i], a.shape[i], b.shape[i]))
			}
			sel := box.sel()
			elems, _, err := src.readSel(a, sel)
			if err != nil {
				return arrayUnit{}, err
			}
			full := arrayFillOf(a.fill, arrayProd(unit))
			ones := slices.Repeat([]int64{1}, len(unit))
			arrayCopy(full, unit, make([]int64, len(unit)), ones, elems, sel.count, make([]int64, len(unit)), ones, sel.count, a.dtype.size)
			return arrayUnit{elems: full}, nil
		})
	})
	if err == nil {
		err = p.flushCells()
	}
	if err != nil {
		return err
	}
	for _, c := range old {
		if f := a.fileOf(c); !written[f] {
			p.place(f, true, nil, nil)
		}
	}
	return nil
}

func (s *Store) stockArrayChange2145(ctx context.Context, x ArrayChange) (res ArrayCommit, err error) {
	switch {
	case x.Create && x.Tree == "":
		x.Tree = newUUIDv7()
	case !validSnapshotUUID(x.Tree) || isOwnerID(x.Tree):
		return res, arrayErr("a tree is named by its ID")
	}
	n := 0
	for _, b := range []bool{len(x.Define) > 0, x.Write != nil, x.Layout != nil, x.Pyramid != nil, x.Remove} {
		if b {
			n++
		}
	}
	if n != 1 {
		return res, arrayErr("a change does one of define, write, layout, pyramid and remove")
	}
	if x.Keep < 0 {
		return res, arrayErr("keep_generations is a number")
	}
	x.Path = arrayClean(x.Path)
	defer s.beginOp()()
	adm, err := s.space.admit(s.root, int64(len(x.data))+1<<20)
	if err != nil {
		return res, err
	}
	defer adm.release()
	var ops []FileTreeOp
	res = ArrayCommit{Tree: x.Tree, Path: x.Path}
	a, err := s.FileTreeApply(x.Tree, FileTreeApplyOptions{Create: x.Create, Expect: x.Expect, Keep: x.Keep, plan: func(head *FileTreeRoot) (bool, error) {
		p := &arrayPlan{s: s, files: &arrayFiles{}, res: &res}
		if head != nil && head.Gen > 0 {
			rd, err := s.FileTreeOpenReader(x.Tree, head.Gen)
			if err != nil {
				return false, err
			}
			defer rd.Close()
			p.files.rd, p.gen = rd, head.Gen
		}
		node, err := p.files.array(x.Path)
		if err != nil {
			return false, err
		}
		if err := p.stockLayout2145(node, x.Layout); err != nil {
			return false, err
		}
		ops, err = p.ops()
		fireTestHook(hookArrayPlanned)
		return false, err
	}}, func(fn func(n int, op *FileTreeOp) error) error {
		for i := range ops {
			if err := cmp.Or(ctx.Err(), fn(i+1, &ops[i])); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return ArrayCommit{}, err
	}
	res.Status, res.Generation, res.Commitment, res.Old = a.Status, a.Root.Gen, hex.EncodeToString(a.Root.commit[:]), a.Dropped
	return res, nil
}
