from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
def rep(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a));s=s.replace(a,b)
rep('type bagHeads struct {\n\tl    []*bagReader\n\trows [][]byte\n}', 'type bagHeads struct {\n\tl    []*bagReader\n\trows [][]byte\n second int // cached least child of root; 0 until known\n}')
rep('h.l, h.rows = nil, nil\n}', 'h.l, h.rows = nil, nil\n h.second=0\n}')
rep('func (h *bagHeads) begin(runs []*bagRun) error {\n','func (h *bagHeads) begin(runs []*bagRun) error {\n h.second=0\n')
rep('h.l[0].close()\n\t\theap.Pop(h)\n\t\treturn nil\n\t}\n\theap.Fix(h, 0)\n\treturn nil\n}', '''h.l[0].close()
        h.second=0
        heap.Pop(h)
        return nil
    }
    n:=h.Len()
    if n<2{return nil}
    // Only root advanced. All other reader rows, including the least child,
    // stay valid until the root changes. The minimum may advance many rows
    // in its current run without rebuilding the same sibling comparison.
    j:=h.second
    if j==0{
        j=1
        if n>2&&h.Less(2,1){j=2}
    }
    if !h.Less(j,0){h.second=j;return nil}
    h.second=0
    h.Swap(0,j)
    // The new root is already fixed. Sift the advanced row down from j,
    // with the identical child and tie comparisons as heap.Fix at root.
    for{
        left:=2*j+1
        if left>=n{break}
        child:=left
        if right:=left+1;right<n&&h.Less(right,left){child=right}
        if !h.Less(child,j){break}
        h.Swap(j,child)
        j=child
    }
    return nil
}''')
p.write_text(s)
