from pathlib import Path
import sys,subprocess
s=Path(sys.argv[1]).read_text()
def replace(a,b):
 global s
 assert s.count(a)==1,(a[:80],s.count(a))
 s=s.replace(a,b)
replace('type locIndex struct {\n','type locIndex struct {\n\tproto *locProto2743\n')
anchor='func (ix *locIndex) primaryCount() int {'
code=r'''
// Test-only immutable resident tree prototype. Flat format remains authoritative
// for serialized generations and disk/ordinal levels.
type locProtoLeaf2743 struct { rows []locRec; p int }
type locProtoLow2743 struct { child [16]*locProtoLeaf2743; n,p int }
type locProtoHigh2743 struct { child [16]*locProtoLow2743; n,p int }
type locProto2743 struct { child [16]*locProtoHigh2743; n,p int }

func (t *locProto2743) rows(yield func(*locRec) bool) {
 for _,a:=range t.child {if a==nil{continue};for _,b:=range a.child{if b==nil{continue};for _,p:=range b.child{if p==nil{continue};for i:=range p.rows{if !yield(&p.rows[i]){return}}}}}
}
func (t *locProto2743) matches(sum *[32]byte) []locRec {
 a:=t.child[sum[0]>>4];if a==nil{return nil};b:=a.child[sum[0]&15];if b==nil{return nil};p:=b.child[sum[1]>>4];if p==nil{return nil}
 i:=sort.Search(len(p.rows),func(i int)bool{return bytes.Compare(p.rows[i].sum[:],sum[:])>=0})
 if i==len(p.rows)||p.rows[i].sum!=*sum{return nil}
 j:=i+1;for j<len(p.rows)&&p.rows[j].sum==*sum{j++};return p.rows[i:j]
}
func (ix *locIndex) protoFlat2743() *locIndex {
 if ix.proto==nil{return ix}
 out:=&locIndex{recs:make([]locRec,0,ix.proto.p),dups:make([]locRec,0,ix.proto.n-ix.proto.p)}
 ix.proto.rows(func(r *locRec)bool{if n:=len(out.recs);n>0&&out.recs[n-1].sum==r.sum{out.dups=append(out.dups,*r)}else{out.recs=append(out.recs,*r)};return true})
 return finishLocIndex(out,false)
}
func locProtoFrom2743(ix *locIndex)(*locProto2743,int) {
 if ix.proto!=nil{return ix.proto,0}
 t:=new(locProto2743);i,j:=0,0
 add:=func(r locRec){
  a,b,c:=r.sum[0]>>4,r.sum[0]&15,r.sum[1]>>4
  if t.child[a]==nil{t.child[a]=new(locProtoHigh2743)};x:=t.child[a]
  if x.child[b]==nil{x.child[b]=new(locProtoLow2743)};y:=x.child[b]
  if y.child[c]==nil{y.child[c]=new(locProtoLeaf2743)};p:=y.child[c]
  if n:=len(p.rows);n==0||p.rows[n-1].sum!=r.sum{p.p++;y.p++;x.p++;t.p++}
  p.rows=append(p.rows,r);y.n++;x.n++;t.n++
 }
 for i<len(ix.recs)&&j<len(ix.dups){if cmpLocRec(&ix.recs[i],&ix.dups[j])<=0{add(ix.recs[i]);i++}else{add(ix.dups[j]);j++}}
 for ;i<len(ix.recs);i++{add(ix.recs[i])};for ;j<len(ix.dups);j++{add(ix.dups[j])}
 return t,t.n
}
func mergeProtoLeaf2743(a,b *locProtoLeaf2743,clash func(*locRec,*locRec))(*locProtoLeaf2743,int){
 if a==nil{return b,0};if b==nil{return a,0}
 p:=&locProtoLeaf2743{rows:make([]locRec,0,len(a.rows)+len(b.rows))}
 var primary locRec;live:=false
 emit:=func(r locRec){
  if live&&primary.sum==r.sum {
   if primary.logical()!=r.logical(){clash(&primary,&r);return}
  }else{primary=r;live=true;p.p++}
  p.rows=append(p.rows,r)
 }
 i,j:=0,0
 for i<len(a.rows)&&j<len(b.rows){if cmpLocRec(&a.rows[i],&b.rows[j])<=0{emit(a.rows[i]);i++}else{emit(b.rows[j]);j++}}
 for ;i<len(a.rows);i++{emit(a.rows[i])};for ;j<len(b.rows);j++{emit(b.rows[j])}
 return p,len(p.rows)
}
func mergeProtoLow2743(a,b *locProtoLow2743,clash func(*locRec,*locRec))(*locProtoLow2743,int){
 if a==nil{return b,0};if b==nil{return a,0};t:=new(locProtoLow2743);copied:=0
 for i:=range t.child{p,n:=mergeProtoLeaf2743(a.child[i],b.child[i],clash);t.child[i]=p;copied+=n;if p!=nil{t.n+=len(p.rows);t.p+=p.p}}
 return t,copied
}
func mergeProtoHigh2743(a,b *locProtoHigh2743,clash func(*locRec,*locRec))(*locProtoHigh2743,int){
 if a==nil{return b,0};if b==nil{return a,0};t:=new(locProtoHigh2743);copied:=0
 for i:=range t.child{p,n:=mergeProtoLow2743(a.child[i],b.child[i],clash);t.child[i]=p;copied+=n;if p!=nil{t.n+=p.n;t.p+=p.p}}
 return t,copied
}
func mergeProto2743(a,b *locIndex,clash func(*locRec,*locRec))(*locIndex,int){
 x,ac:=locProtoFrom2743(a);y,bc:=locProtoFrom2743(b);t:=new(locProto2743);copied:=ac+bc
 for i:=range t.child{p,n:=mergeProtoHigh2743(x.child[i],y.child[i],clash);t.child[i]=p;copied+=n;if p!=nil{t.n+=p.n;t.p+=p.p}}
 return &locIndex{proto:t},copied
}
func (ix *locIndex) protoRows2743(yield func(*locRec)bool){
 if ix.proto!=nil{ix.proto.rows(yield);return}
 for _,run:=range [][]locRec{ix.recs,ix.dups}{for i:=range run{if !yield(&run[i]){return}}}
}

'''
replace(anchor,code+anchor+'\n\tif ix.proto!=nil{return ix.proto.p}')
replace('func (ix *locIndex) size() int {','func (ix *locIndex) size() int {\n\tif ix.proto!=nil{return ix.proto.n}')
replace('func (ix *locIndex) find(sum *[32]byte) *locRec {','func (ix *locIndex) find(sum *[32]byte) *locRec {\n\tif ix.proto!=nil {if rows:=ix.proto.matches(sum);len(rows)>0{return &rows[0]};return nil}')
replace('func (ix *locIndex) dupsOf(sum *[32]byte) []locRec {','func (ix *locIndex) dupsOf(sum *[32]byte) []locRec {\n\tif ix.proto!=nil {if rows:=ix.proto.matches(sum);len(rows)>1{return rows[1:]};return nil}')
replace('func (ix *locIndex) findN(sums []*[32]byte, out []*locRec) {','func (ix *locIndex) findN(sums []*[32]byte, out []*locRec) {\n\tif ix.proto!=nil {for i,sum:=range sums{out[i]=ix.find(sum)};return}')
replace('func mergeLevels(levels []*locIndex, gone func(r *locRec) bool, filter bool, onClash func(prim, rep *locRec)) *locIndex {','''func mergeLevels(levels []*locIndex, gone func(r *locRec) bool, filter bool, onClash func(prim, rep *locRec)) *locIndex {
 if slices.ContainsFunc(levels,func(ix *locIndex)bool{return ix.proto!=nil}){levels=slices.Clone(levels);for i,ix:=range levels{levels[i]=ix.protoFlat2743()}}
''')
a='''\t\tlocSyncRecordsIn.Add(int64(levels[i].size() + levels[i+1].size()))
\t\tm := mergeLevels(levels[i:i+2], gone, true, onClash)'''
b='''\t\tvar m *locIndex
\t\tif locTreePrototype2743 && gone==nil && levels[i].size()+levels[i+1].size()>=512 && !levels[i].fixed() && !levels[i+1].fixed(){
\t\t\tvar copied int
\t\t\tm,copied=mergeProto2743(levels[i],levels[i+1],onClash)
\t\t\tlocSyncRecordsIn.Add(int64(copied))
\t\t\tlocTreeMerges2743.Add(1)
\t\t}else{
\t\t\tlocSyncRecordsIn.Add(int64(levels[i].size() + levels[i+1].size()))
\t\t\tm=mergeLevels(levels[i:i+2], gone, true, onClash)
\t\t}'''
replace(a,b)
replace('func newLevelCursor(ix *locIndex) *levelCursor {','func newLevelCursor(ix *locIndex) *levelCursor {\n\tix=ix.protoFlat2743()')
replace('ix = *st.levels[0]','ix = *st.levels[0].protoFlat2743()')
replace('func (st *packState) openRecords(ix *locIndex) (n int) {','func (st *packState) openRecords(ix *locIndex) (n int) {\n\tif ix.proto!=nil{ix.proto.rows(func(r *locRec)bool{if st.packs[r.packIdx()].open{n++};return true});return n}')
a='''\tn := 0
\tfor _, run := range [][]locRec{ix.recs, ix.dups} {'''
replace(a,'''\tn := 0
\tif ix.proto!=nil{ix.proto.rows(func(r *locRec)bool{if st.isGone(r.packIdx()){n++};return true});return n}
\tfor _, run := range [][]locRec{ix.recs, ix.dups} {''')
replace('''\t\td := ix.disk
\t\tif d == nil {
\t\t\tfor i := range ix.recs {''','''\t\tif ix.proto!=nil {
\t\t\tvar prior [32]byte;have:=false
\t\t\tix.proto.rows(func(r *locRec)bool{if have&&prior==r.sum{return true};prior,have=r.sum,true;return yield(r)})
\t\t\treturn
\t\t}
\t\td := ix.disk
\t\tif d == nil {
\t\t\tfor i := range ix.recs {''')
for dest in ['redo','sums']:
 a=f'''\t\tfor i := range ix.recs {{
\t\t\t{dest}[ix.recs[i].sum] = struct{{}}{{}}
\t\t}}
\t\tfor i := range ix.dups {{
\t\t\t{dest}[ix.dups[i].sum] = struct{{}}{{}}
\t\t}}'''
 b=f'''\t\tfor r:=range ix.iterPrimaries() {{{dest}[r.sum]=struct{{}}{{}}}}'''
 replace(a,b)
out=Path(sys.argv[2]);out.mkdir(parents=True,exist_ok=True);p=out/'zeros3.go';p.write_text(s)
subprocess.run(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt','-w',str(p)],check=True)
