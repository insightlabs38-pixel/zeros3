from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def sub(a,b):
 global s
 assert s.count(a)==1,(a[:100],s.count(a));s=s.replace(a,b,1)
sub('Batches  int64    `json:"batches"`\n}', 'Batches  int64    `json:"batches"`\n\tSummaryNodes int64 `json:"summary_nodes,omitempty"`\n\tSummaryHits int64 `json:"summary_hits,omitempty"`\n}')
sub('by     *tqIndex // what gives the rows, if not the source itself\n}', 'by     *tqIndex // what gives the rows, if not the source itself\n\tsummary *TypedRangeSummaryRequest // fully proved aggregate interval\n}')
sub('if err := p.index(indexes, fixed); err != nil {\n\t\treturn nil, err\n\t}\n\tslices.SortFunc(p.ranges,','''if err := p.index(indexes, fixed); err != nil {
        return nil, err
    }
    p.chooseRangeSummary()
    slices.SortFunc(p.ranges,''')
insert='''// chooseRangeSummary proves that the entire predicate denotes the native
// primary-key prefix (or whole root). One fixed-width field is shared among
// min/max/count and count(*); no residual expression or explicit access path
// is skipped, and the ordinary max_read semantics remain unmodified.
func (p *tqPlan) chooseRangeSummary() {
    x,ok:=p.src.(*tqTypedRows)
    if !ok||p.q.MaxRead!=0||p.q.Index!=""||p.by!=nil||len(p.aggs)==0||len(p.ranges)!=1{return}
    field:=-1
    for _,a:=range p.aggs {
       if a.op!="count"&&a.op!="min"&&a.op!="max"{return}
       if a.field<0{continue}
       if p.fields[a.field].Type.bytes(){return}
       if field>=0&&field!=a.field{return}
       field=a.field
    }
    if field<0{return} // retain existing root-count plan
    prefix:=make([]TypedValue,len(p.conj));seen:=make([]bool,len(prefix))
    for _,n:=range p.conj {
       if n.op!="eq"||n.other>=0||n.null||n.val.State!=TypedPresent||n.field<0||n.field>=len(p.fields){return}
       f:=p.fields[n.field];k:=f.Key-1
       if f.class==tqClassFloat||k<0||k>=len(prefix)||seen[k]{return}
       prefix[k]=n.val;seen[k]=true
    }
    lo,hi,err:=x.t.bounds(&TypedScan{Prefix:prefix})
    if err!=nil||p.ranges[0]!=(tqRange{lo,hi}) {return}
    p.summary=&TypedRangeSummaryRequest{Field:p.fields[field].Name,Prefix:prefix}
    p.ranges=nil;p.res.Stats.Path="summary-range"
}

'''
sub('// token names the place after a row: a digest of the query, the generation and the place | u8 1 if sorted | values | the key.',insert+'// token names the place after a row: a digest of the query, the generation and the place | u8 1 if sorted | values | the key.')
sub('st.Selected = p.src.count()\n\t}\n\tlimit := p.q.Limit','''st.Selected = p.src.count()
    } else if p.summary!=nil {
        q,err:=p.src.(*tqTypedRows).t.SummarizeRange(ctx,*p.summary);if err!=nil{return nil,err}
        for _,a:=range p.aggs {
            if a.field<0{a.n=q.Rows;continue}
            a.n=q.Present
            if a.op=="min"{a.best=q.Min}else if a.op=="max"{a.best=q.Max}
        }
        st.Selected,st.RowsRead,st.Decoded,st.SummaryNodes,st.SummaryHits=q.Rows,q.RowsDecoded,q.RowsDecoded,q.NodesRead,q.MemoHits
    }
    limit := p.q.Limit''')
Path(sys.argv[2]).write_text(s)
