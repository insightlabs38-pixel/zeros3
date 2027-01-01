from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def sub(a,b):
 global s
 assert s.count(a)==1,(a[:120],s.count(a));s=s.replace(a,b,1)
sub('Path     string   `json:"path"`             // keys (ranges of them), index, all, count (the root says it) or none (nothing can be selected)','Path     string   `json:"path"`             // keys, index, all, count (root), count-prefix, or none')
sub('Batches  int64    `json:"batches"`\n}', 'Batches  int64    `json:"batches"`\n\tCountNodes int64 `json:"count_nodes,omitempty"`\n\tCountHits int64 `json:"count_hits,omitempty"`\n}')
sub('by     *tqIndex // what gives the rows, if not the source itself\n}', 'by     *tqIndex // what gives the rows, if not the source itself\n\tcountPrefix []TypedValue // proved exact consecutive leading equality predicates\n}')
sub('if err := p.index(indexes, fixed); err != nil {\n\t\treturn nil, err\n\t}\n\tslices.SortFunc(p.ranges,','''if err := p.index(indexes, fixed); err != nil {
        return nil, err
    }
    p.chooseCountPrefix()
    slices.SortFunc(p.ranges,''')
insert='''// chooseCountPrefix admits only a complete conjunction of distinct, exact
// nonfloating primary-key equality predicates over consecutive leading fields.
// An equal native byte range is independently required; no residual predicate,
// explicit access path, or read-budget semantics is skipped.
func (p *tqPlan) chooseCountPrefix() {
    x,ok:=p.src.(*tqTypedRows)
    if !ok||p.q.MaxRead!=0||p.q.Index!=""||p.by!=nil||p.res.Stats.Path!="keys"||len(p.ranges)!=1||len(p.conj)==0||len(p.aggs)==0||slices.ContainsFunc(p.aggs,func(a *tqAgg)bool{return a.op!="count"||a.field>=0}){return}
    prefix:=make([]TypedValue,len(p.conj));seen:=make([]bool,len(prefix))
    for _,n:=range p.conj {
        if n.op!="eq"||n.other>=0||n.null||n.val.State!=TypedPresent||n.field<0||n.field>=len(p.fields){return}
        f:=p.fields[n.field];k:=f.Key-1
        if f.class==tqClassFloat||k<0||k>=len(prefix)||seen[k]{return}
        seen[k]=true;prefix[k]=n.val
    }
    lo,hi,err:=x.t.bounds(&TypedScan{Prefix:prefix});if err!=nil||p.ranges[0]!=(tqRange{lo,hi}){return}
    p.countPrefix=prefix;p.ranges=nil;p.res.Stats.Path="count-prefix"
}

'''
sub('// token names the place after a row: a digest of the query, the generation and the place | u8 1 if sorted | values | the key.',insert+'// token names the place after a row: a digest of the query, the generation and the place | u8 1 if sorted | values | the key.')
sub('st.Selected = p.src.count()\n\t}\n\tlimit := p.q.Limit','''st.Selected = p.src.count()
    } else if st.Path=="count-prefix" {
        c,err:=p.src.(*tqTypedRows).t.CountRows(ctx,TypedRangeCount{Prefix:p.countPrefix});if err!=nil{return nil,err}
        for _,a:=range p.aggs{a.n=c.Rows};st.Selected,st.CountNodes,st.CountHits=c.Rows,c.NodesRead,c.CountHits
    }
    limit := p.q.Limit''')
Path(sys.argv[2]).write_text(s)
