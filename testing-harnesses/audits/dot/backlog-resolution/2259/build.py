from pathlib import Path
import sys
p=Path(sys.argv[1]).read_text();d=Path(sys.argv[2])
def sub(x,y):
 global p
 assert p.count(x)==1,(x,p.count(x))
 p=p.replace(x,y)
sub('streamStateVersion = 1','streamStateVersion = 2')
sub('''\tHashState string      `json:"hash_state"` // of that SHA-256, for the next build''','''    HashState string      `json:"hash_state"` // of that SHA-256, for the next build
    Receipt *StreamProof `json:"source_receipt,omitempty"` // version2 segment boundary at End''')
sub('''\t\t\tif c.Version != streamStateVersion {
\t\t\t\treturn nil, fmt.Errorf("stream state: the catalog has version %d; this program reads %d", c.Version, streamStateVersion)''','''            if c.Version != 1 && c.Version != streamStateVersion {
                return nil, fmt.Errorf("stream state: the catalog has version %d; this program reads 1 and %d", c.Version, streamStateVersion)''')
sub('''\t\tif p := c.newest(); p != nil && (g.Start != p.Start || g.End < p.End) {''','''        if c.Version == 1 && g.Receipt != nil { return errors.New("version 1 generation has a source receipt") }
        if c.Version == streamStateVersion {
            p:=g.Receipt
            if p==nil || g.Start<0 || g.End<g.Start || g.Gap<0 || g.Gap>g.End-g.Start || p.Base<0 || p.Base>g.End || p.Covered<0 || p.Covered>g.End-p.Base || (g.End>0 || p.Link!="" || p.Rest!="") && (!isLowerHex(p.Link,64)||!isLowerHex(p.Rest,64)) {
                return errors.New("invalid state source receipt")
            }
        }
        if p := c.newest(); p != nil && (g.Start != p.Start || g.End < p.End) {''')
sub('''\tif scat.start > next.End {
\t\tif !opt.SkipGap {''','''    var check *streamCheck
    if prev!=nil {
        if hex.EncodeToString(h.Sum(nil))!=prev.Source { return StateGeneration{},errors.New("stream state: saved source hash differs") }
        if cat.Version==streamStateVersion && scat.start<=next.End {
            cur:=&StreamCursor{Version:streamCursorVersion,Stream:cat.Stream,StreamPoint:StreamPoint{Offset:prev.End,Proof:*prev.Receipt}}
            if _,err:=c.s.prove(ctx,scat,cur,&check);err!=nil {return StateGeneration{},err}
        }
    }
    if scat.start > next.End {
        if !opt.SkipGap {''')
sub('''\tafter := next.End
\tif err := c.s.read(ctx, a, StreamQuery{After: &after}); err != nil {
\t\treturn StateGeneration{}, err
\t}''','''    after := next.End
    q:=StreamQuery{After:&after,check:check}
    if cat.Version==streamStateVersion {
        if err:=c.s.readFrom(ctx,a,&q,scat);err!=nil{return StateGeneration{},err}
        pt:=q.reach
        if pt.Offset!=a.end {
            // With no new bytes retain the already proved boundary, or the
            // native start point. Never invent a receipt at a later offset.
            if a.end==after && prev!=nil && prev.End==after {pt=StreamPoint{Offset:prev.End,Proof:*prev.Receipt}
            } else if a.end==scat.start {pt=scat.startPoint()}
        }
        if pt.Offset!=a.end{return StateGeneration{},errors.New("stream state: source receipt boundary differs")}
        next.Receipt=&pt.Proof
    } else if err:=c.s.read(ctx,a,q);err!=nil {return StateGeneration{},err}''')
sub('''\tSource     string      `json:"source"`
\tGap        int64       `json:"gap,omitempty"`
\tCounts     StateCounts `json:"counts"`''','''    Source string `json:"source"`
    SourceReceipt *StreamProof `json:"source_receipt,omitempty"`
    Gap int64 `json:"gap,omitempty"`
    Counts StateCounts `json:"counts"`''')
sub('''Source: g.Source, Gap: g.Gap, Counts: g.Counts, Runs: len(g.Runs)''','''Source: g.Source, SourceReceipt:g.Receipt, Gap: g.Gap, Counts: g.Counts, Runs: len(g.Runs)''')
sub('''\tRebuilt    bool     `json:"rebuilt"` // from the stream, and every entry compared
\tProblems''','''    Rebuilt bool `json:"rebuilt"` // from the stream, and every entry compared
    SourceReceipt string `json:"source_receipt,omitempty"` // native segment proof method; not full rebuild
    Problems''')
sub('''\tif g.Gap > 0 || scat.start > g.Start {
\t\tv.Problems = append(v.Problems, fmt.Sprintf("not rebuilt:''','''    if g.Receipt!=nil {
        if scat.start>g.End {
            v.SourceReceipt="expired"
        } else {
            cur:=&StreamCursor{Version:streamCursorVersion,Stream:cat.Stream,StreamPoint:StreamPoint{Offset:g.End,Proof:*g.Receipt}}
            how,err:=c.s.prove(ctx,scat,cur,nil)
            if err!=nil{v.Problems=append(v.Problems,err.Error());return v,nil}
            v.SourceReceipt=how
        }
    }
    if g.Gap > 0 || scat.start > g.Start {
        v.Problems = append(v.Problems, fmt.Sprintf("not rebuilt:''')
(d/'candidate.go').write_text(p)
