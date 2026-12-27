from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text();i=s.index('func (c *streamStateClient) query(');j=s.index('\n}\n',i)+2
f=s[i:j]
a='sp := &cat.Spec\n\tmerged := map[string][]byte{}'
b='''sp := &cat.Spec
	var selectedKeys []string
	if sp.Kind == "window" && len(q.Keys) != 0 {
		selectedKeys = slices.Clone(q.Keys)
		slices.Sort(selectedKeys)
	}
	merged := map[string][]byte{}'''
assert a in f;f=f.replace(a,b,1)
a='''		for _, b := range order {
			data, err := c.block(ctx, ix, b)'''
b='''		for _, b := range order {
			if len(selectedKeys) != 0 && b+1 < len(ix.blocks) {
				lo, hi := ix.blocks[b].first, ix.blocks[b+1].first
				if len(lo) >= 9 && len(hi) >= 9 && lo[0] == 'w' && bytes.Equal(lo[:9], hi[:9]) {
					at, _ := slices.BinarySearch(selectedKeys, string(lo[9:]))
					if at == len(selectedKeys) || selectedKeys[at] >= string(hi[9:]) {
						continue
					}
				}
			}
			data, err := c.block(ctx, ix, b)'''
assert a in f;f=f.replace(a,b,1).replace('func (c *streamStateClient) query(','func (c *streamStateClient) querySelective2380(',1)
Path(sys.argv[2]).write_text('package main\nimport("context";"bytes";"fmt";"slices")\n'+f+'\n')
