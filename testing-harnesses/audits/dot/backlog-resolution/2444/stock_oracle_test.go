package main

import (
	"slices"
	"strings"
)

func stockExpCompareWith2444(a, b *ExperimentRecord, lists func(x *ExperimentRecord, member, ext string) ([]byte, error)) (*ExperimentDiff, error) {
	d := &ExperimentDiff{From: volKey(a.Series, a.Generation), To: volKey(b.Series, b.Generation), Members: []ExpMemberDiff{}}
	for _, p := range a.Parts {
		i := slices.IndexFunc(b.Parts, func(q ExperimentPart) bool { return q.Member == p.Member })
		if i < 0 {
			d.Members = append(d.Members, ExpMemberDiff{Member: p.Member, Role: p.Role, Status: "removed"})
			continue
		}
		q := &b.Parts[i]
		m := ExpMemberDiff{Member: p.Member, Role: q.Role, Physical: p.Physical == q.Physical, Logical: p.Logical == q.Logical}
		switch {
		case m.Physical && m.Logical:
			m.Status = "same"
		case m.Logical:
			m.Status = "layout"
		default:
			m.Status = "changed"
		}
		switch {
		case p.Checkpoint != nil && q.Checkpoint != nil:
			was := map[string]string{}
			for _, t := range p.Checkpoint.Tensors {
				was[t.Dir+"\x00"+t.Name] = t.SHA256
			}
			for _, t := range q.Checkpoint.Tensors {
				switch v, ok := was[t.Dir+"\x00"+t.Name]; {
				case !ok:
					m.Added++
				case v != t.SHA256:
					m.Changed++
				default:
					m.Kept++
				}
				delete(was, t.Dir+"\x00"+t.Name)
			}
			m.Removed = len(was)
		case p.Corpus != nil && q.Corpus != nil && (p.Corpus.Root != "" || q.Corpus.Root != ""):
			m.Sequence = p.Corpus.Sequence == q.Corpus.Sequence // samples by `zeros3 corpus diff`
		case p.Corpus != nil && q.Corpus != nil:
			la, err := lists(a, p.Member, ".samples")
			if err != nil {
				return nil, err
			}
			lb, err := lists(b, q.Member, ".samples")
			if err != nil {
				return nil, err
			}
			was := map[string]int{}
			for l := range strings.Lines(string(la)) {
				was[expSampleIdentity(l)]++
			}
			for l := range strings.Lines(string(lb)) {
				if k := expSampleIdentity(l); was[k] > 0 {
					was[k]--
					m.Kept++
				} else {
					m.Added++
				}
			}
			for _, n := range was {
				m.Removed += n
			}
			m.Sequence = p.Corpus.Sequence == q.Corpus.Sequence
		case p.Image != nil && q.Image != nil, p.Cache != nil && q.Cache != nil, p.Actions != nil && q.Actions != nil: // blobs by digest, actions by key (section 16zj8)
			ext := map[bool]string{true: expBlobsExt, false: expActionsExt}[p.Image != nil]
			la, err := lists(a, p.Member, ext)
			if err != nil {
				return nil, err
			}
			lb, err := lists(b, q.Member, ext)
			if err != nil {
				return nil, err
			}
			was := map[string]string{}
			for l := range strings.Lines(string(la)) {
				k, v, _ := strings.Cut(l, "\t")
				was[k] = v
			}
			for l := range strings.Lines(string(lb)) {
				k, v, _ := strings.Cut(l, "\t")
				switch w, ok := was[k]; {
				case !ok:
					m.Added++
				case w != v:
					m.Changed++
				default:
					m.Kept++
				}
				delete(was, k)
			}
			m.Removed = len(was)
		}
		d.Members = append(d.Members, m)
	}
	for _, q := range b.Parts {
		if !slices.ContainsFunc(a.Parts, func(p ExperimentPart) bool { return p.Member == q.Member }) {
			d.Members = append(d.Members, ExpMemberDiff{Member: q.Member, Role: q.Role, Status: "added"})
		}
	}
	return d, nil
}
