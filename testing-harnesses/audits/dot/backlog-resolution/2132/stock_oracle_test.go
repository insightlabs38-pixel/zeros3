package main

import (
	"archive/tar"
	"cmp"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

func (g *cpGen) stockWalk2132(ctx context.Context, plan CorpusPlan, from, count int64, fn func(pos int64, r *cpRec) error) error {
	if err := plan.check(); err != nil {
		return err
	}
	names := g.sourceNames()
	world, rank := int64(plan.World), int64(plan.Rank)
	j := int64(0) // global position in the split's sequence
	done := false
	emit := func(r *cpRec) error {
		if done {
			return nil
		}
		if j%world == rank {
			if local := j / world; local >= from {
				if count >= 0 && local >= from+count {
					done = true
					return nil
				}
				if err := fn(local, r); err != nil {
					return err
				}
			}
		}
		j++
		return nil
	}
	// skip says whether n positions from j on hold none that the rank wants; they are counted then.
	skip := func(n int64) bool {
		if plan.Split != "" && g.head.Split.By != "" || n == 0 {
			return false
		}
		last := j + n - 1
		if last < rank || (last-rank)/world < from {
			j += n
			return true
		}
		return false
	}
	inSplit := func(r *cpRec) bool {
		return plan.Split == "" || g.head.Split.of(r, names) == plan.Split
	}
	pages := g.head.Pages
	switch plan.Shuffle {
	case "none":
		for i := 0; i < len(pages) && !done; i++ {
			if skip(int64(pages[i].Samples)) {
				continue
			}
			l, err := g.page(i)
			if err != nil {
				return err
			}
			g.spansOf(i, l)
			for _, r := range l {
				if inSplit(r) {
					if err := emit(r); err != nil {
						return err
					}
				}
			}
			if err := cmp.Or(ctx.Err(), g.flushed()); err != nil {
				return err
			}
			g.dropSpans(i)
		}
	case "global":
		var all []cpKeyed
		for i := range pages {
			l, err := g.page(i)
			if err != nil {
				return err
			}
			for _, r := range l {
				if inSplit(r) {
					all = append(all, cpKeyed{cpOrderKey(plan.Seed, plan.Epoch, hex.EncodeToString(r.id[:])), int64(len(all)), r})
				}
			}
		}
		cpSortKeyed(all)
		for i := 0; i < len(all) && !done; i++ {
			if err := emit(all[i].rec); err != nil {
				return err
			}
		}
	case "window":
		order := make([]cpKeyed, len(pages))
		for i := range pages {
			order[i] = cpKeyed{k: cpOrderKey(plan.Seed, plan.Epoch, "page\x00"+pages[i].FirstID), at: int64(i)}
		}
		cpSortKeyed(order)
		for w := 0; w < len(order) && !done; w += plan.Window {
			win := order[w:min(w+plan.Window, len(order))]
			n := int64(0)
			for _, x := range win {
				n += int64(pages[x.at].Samples)
			}
			if skip(n) {
				continue
			}
			ls := make([][]*cpRec, len(win))
			errs := make([]error, len(win))
			parallelFor(len(win), min(4, len(win)), 1, func(k int) { ls[k], errs[k] = g.page(int(win[k].at)) })
			if err := errors.Join(errs...); err != nil {
				return err
			}
			for k, l := range ls {
				g.spansOf(int(win[k].at), l)
			}
			var all []cpKeyed
			for _, l := range ls {
				for _, r := range l {
					if inSplit(r) {
						all = append(all, cpKeyed{cpOrderKey(plan.Seed, plan.Epoch, hex.EncodeToString(r.id[:])), int64(len(all)), r})
					}
				}
			}
			cpSortKeyed(all)
			for _, x := range all {
				if err := emit(x.rec); err != nil {
					return err
				}
			}
			if err := cmp.Or(ctx.Err(), g.flushed()); err != nil {
				return err
			}
			for _, x := range win {
				g.dropSpans(int(x.at))
			}
		}
	}
	return nil
}

func (s *Store) stockCorpusStream2132(ctx context.Context, q CorpusQuery, w io.Writer, started func()) error {
	g, err := s.cpOpen(q.Tree, q.Generation)
	if err != nil {
		return err
	}
	defer g.close()
	if q.Commitment != "" && q.Commitment != hex.EncodeToString(g.root.commit[:]) {
		return fmt.Errorf("%w: corpus %s@%d has another commitment", errVolumeConflict, q.Tree, g.root.Gen)
	}
	if err := q.Plan.check(); err != nil {
		return err
	}
	if started != nil {
		started()
	}
	if q.Format == "index" {
		enc := json.NewEncoder(w)
		enc.SetEscapeHTML(false)
		if err := enc.Encode(CorpusIndexHead{q.Tree, g.root.Gen, hex.EncodeToString(g.root.commit[:]), g.head.Root, q.Plan, q.From}); err != nil {
			return err
		}
		return g.stockWalk2132(ctx, q.Plan, q.From, q.Count, func(pos int64, r *cpRec) error {
			x := CorpusIndexLine{Position: pos, ID: hex.EncodeToString(r.id[:]), Key: r.key}
			for _, p := range r.parts {
				x.Parts = append(x.Parts, CorpusIndexRange{p.name, corpusData + p.item.Path, p.off, p.n})
			}
			return enc.Encode(&x)
		})
	} else if q.Format != "" && q.Format != "tar" {
		return cpErr("format is tar or index, not %q", q.Format)
	}
	tw := tar.NewWriter(w)
	last := ""
	var batch []*cpRec
	var at []int64
	flush := func() error {
		data := make([][][]byte, len(batch))
		errs := make([]error, len(batch))
		parallelFor(len(batch), min(8, maintWorkers()), 4, func(i int) {
			if data[i], errs[i] = g.sample(batch[i]); errs[i] != nil {
				return
			}
			if cpSampleID(cpNames(batch[i]), data[i]) != batch[i].id {
				errs[i] = fmt.Errorf("%w: sample %x has other bytes than its ID", errCorpus, batch[i].id[:8])
			}
		})
		if err := errors.Join(errs...); err != nil {
			return err
		}
		for i, r := range batch {
			key := r.key
			if key == last {
				key = fmt.Sprintf("%s~%d", key, at[i])
			}
			last = key
			for k, p := range r.parts {
				if err := cpTarFile(tw, key+"."+p.name, data[i][k]); err != nil {
					return err
				}
			}
			if q.Meta {
				m, _ := json.Marshal(map[string]any{"id": hex.EncodeToString(r.id[:]), "position": at[i], "key": r.key, "generation": g.root.Gen, "root": g.head.Root})
				if err := cpTarFile(tw, key+".zeros3.json", m); err != nil {
					return err
				}
			}
		}
		batch, at = batch[:0], at[:0]
		return nil
	}
	g.flush = flush
	err = g.stockWalk2132(ctx, q.Plan, q.From, q.Count, func(pos int64, r *cpRec) error {
		if batch, at = append(batch, r), append(at, pos); len(batch) == cpAhead {
			return flush()
		}
		return nil
	})
	if err == nil {
		err = flush()
	}
	if err != nil {
		return err
	}
	return tw.Close()
}
