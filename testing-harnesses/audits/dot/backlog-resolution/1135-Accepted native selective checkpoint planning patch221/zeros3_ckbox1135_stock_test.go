package main

import (
	"cmp"
	"fmt"
	"path"
	"slices"
)

func (c *CheckpointReader) boxes1135Stock(want []CheckpointBox) ([]ckBox, error) {
	by := map[string][]CheckpointTensor{}
	for _, t := range c.Tensors() {
		by[t.Name] = append(by[t.Name], t)
	}
	out := make([]ckBox, len(want))
	for i, x := range want {
		found := slices.DeleteFunc(slices.Clone(by[x.Name]), func(t CheckpointTensor) bool {
			return x.Dir != "" && t.Dir != x.Dir || x.Format != "" && t.Format != x.Format
		})
		if len(found) != 1 {
			return nil, fmt.Errorf("%w: %d tensors are named %q (a directory and a format choose one)", errCheckpointChoice, len(found), path.Join(x.Dir, x.Name))
		}
		b, err := found[0].box(x.From, x.To)
		if err != nil {
			return nil, err
		}
		b.name = cmp.Or(x.As, x.Name)
		out[i] = b
	}
	return out, nil
}
