from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text();i=s.index('func (c *streamStateClient) query(');j=s.index('\n}\n',i)+2
f=s[i:j]
g=f.replace('blocks := map[int][][]byte{} // block -> keys asked for in it (nil: all of it)','''var blocks map[int][][]byte // point-selected blocks and their exact requested keys
		var order []int''',1)
g=g.replace('case len(q.Keys) > 0 && sp.Kind == "latest":\n\t\t\tfor _, k := range q.Keys {','''case len(q.Keys) > 0 && sp.Kind == "latest":
			blocks = make(map[int][][]byte)
			for _, k := range q.Keys {''',1)
a='''		default:
			lo, hi := []byte{'k'}, []byte{'l'}'''
b='''			order = make([]int, 0, len(blocks))
			for b := range blocks {
				order = append(order, b)
			}
			slices.Sort(order)
		default:
			lo, hi := []byte{'k'}, []byte{'l'}'''
assert a in g;g=g.replace(a,b,1)
a='''			for b := range ix.blocks {
				last := []byte{0xff}
				if b+1 < len(ix.blocks) {
					last = ix.blocks[b+1].first
				}
				if bytes.Compare(last, lo) > 0 && bytes.Compare(ix.blocks[b].first, hi) < 0 {
					blocks[b] = nil
				}
			}
			_ = hi
		}
		order := make([]int, 0, len(blocks))
		for b := range blocks {
			order = append(order, b)
		}
		slices.Sort(order)'''
b='''			first, end := ix.queryRangeBlocks(lo, hi)
			order = make([]int, 0, max(0, end-first))
			for b := first; b < end; b++ {
				order = append(order, b)
			}
		}'''
assert a in g;g=g.replace(a,b,1)
method='''

// queryRangeBlocks preserves the original strict interval overlap, including
// inverted bounds that happen to straddle one existing block. Query bounds
// use the native latest/window key prefix and never exceed the final sentinel.
func (ix *stateRunIndex) queryRangeBlocks(lo, hi []byte) (int, int) {
	first := max(0, ix.blockOf(lo))
	end, _ := slices.BinarySearchFunc(ix.blocks, hi, func(b stateBlockRef, k []byte) int { return bytes.Compare(b.first, k) })
	return first, end
}'''
Path(sys.argv[2]).write_text(s[:i]+g+method+s[j:])
Path(sys.argv[3]).write_text('package main\nimport("context";"bytes";"fmt";"slices")\n'+f.replace('func (c *streamStateClient) query(', 'func (c *streamStateClient) stockQuery2379(',1)+'\n')
