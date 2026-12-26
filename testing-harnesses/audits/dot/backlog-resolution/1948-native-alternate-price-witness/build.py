import pathlib,sys,difflib,subprocess,os
base=pathlib.Path(sys.argv[1]);d=pathlib.Path(sys.argv[2]);s=base.read_text();o=s
def one(a,b):
 global o
 assert o.count(a)==1,(a[:100],o.count(a));o=o.replace(a,b,1)
one('''type authCand struct {
\trec   *authRecord
\tblob  []byte
\tadded int64
\tpins  []int
\tplan  AuthPlan
}''','''type authCand struct {
    rec *authRecord
    blob []byte
    added int64
    pins []int
    plan AuthPlan
    priceWitness *authDeltaPriceWitness // actual alternate candidate price dependencies
}

// Plan-only witness: a bounded set of effective component presence and pin
// costs from every candidate priced, not the alternative payloads themselves.
// It is not authority. A large or incomplete witness simply forces fresh work.
type authDeltaPriceWitness struct {
    pieces map[[32]byte]bool
    pins map[int]int64
    valid bool
    current bool
}

func (w *authDeltaPriceWitness) invalidate() {
    if w != nil { w.valid=false; w.pieces=nil; w.pins=nil }
}

func (w *authDeltaPriceWitness) piece(sum [32]byte,present bool) {
    if w==nil||!w.valid{return}
    if was,ok:=w.pieces[sum];ok {
        if was!=present { w.invalidate() }
        return
    }
    if len(w.pieces)>=512 { w.invalidate();return }
    if w.pieces==nil {w.pieces=map[[32]byte]bool{}}
    w.pieces[sum]=present
}
func (w *authDeltaPriceWitness) pin(i int,cost int64) {
    if w==nil||!w.valid{return}
    if was,ok:=w.pins[i];ok&&was!=cost {w.invalidate();return}
    if w.pins==nil {w.pins=map[int]int64{}}
    w.pins[i]=cost
}
func (m *authMigrator) deltaWitnessMatches(o *authObj,w *authDeltaPriceWitness) bool {
    if w==nil||!w.valid||w.current!=m.pol.PriceCurrentStorage{return false}
    targets:=map[[32]byte]bool{}
    for _,c:=range o.man.Chunks {
        sum,e:=decodeHexSHA256(c.SHA256);if e!=nil{return false};targets[sum]=true
    }
    for sum,was:=range w.pieces {
        refs:=m.refs[sum];if targets[sum]{refs--}
        if was!=(refs>0){return false}
    }
    for j,was:=range w.pins {
        if j<0||j>=len(m.order){return false}
        var cost int64
        if !m.order[j].hasRec {
            pin,e:=authPinFor(m.order[j]);if e!=nil{return false}
            b,e:=pin.marshal();if e!=nil{return false};cost=int64(len(b))
        }
        if was!=cost{return false}
    }
    return true
}''')
# Keep all existing callers and exact price behavior. Optional witness records
# actual effective refs/pin dependencies only during bestDelta plan capture.
a=o.index('func (m *authMigrator) deltaAddedBytes(');z=o.index('// allocatedWindowDelta',a)
f=o[a:z]
old='func (m *authMigrator) deltaAddedBytes(o *authObj, rec *authRecord, blob []byte, pins []int, comp *packCompressor) (int64, error) {'
assert f.count(old)==1
f=f.replace(old,old+'\n return m.deltaAddedBytesWitness(o,rec,blob,pins,comp,nil)\n}\n\nfunc (m *authMigrator) deltaAddedBytesWitness(o *authObj, rec *authRecord, blob []byte, pins []int, comp *packCompressor,w *authDeltaPriceWitness) (int64, error) {')
old='\t\tif refs <= 0 {'
assert f.count(old)==1;f=f.replace(old,'\t\tw.piece(p.SHA,refs>0)\n'+old)
old='\t\tbase := m.order[j]\n\t\tif base.hasRec {'
assert f.count(old)==1;f=f.replace(old,'\t\tbase := m.order[j]\n\t\tif base.hasRec {\n\t\t\tw.pin(j,0)')
f=f.replace('\t\tadded += int64(len(body))\n\t}\n\treturn added, nil','\t\tw.pin(j,int64(len(body)))\n\t\tadded += int64(len(body))\n\t}\n\treturn added, nil')
o=o[:a]+f+o[z:]
a=o.index('func (m *authMigrator) bestDelta(');z=o.index('// source returns',a);f=o[a:z]
old='\tvar best *authCand'
assert f.count(old)==1;f=f.replace(old,'\tvar witness *authDeltaPriceWitness\n\tif pol.cache!=nil&&!pol.Apply&&len(srcs)>1{witness=&authDeltaPriceWitness{valid:true,current:pol.PriceCurrentStorage}}\n'+old)
old='m.deltaAddedBytes(o, rec, blob, bj, comp)'
assert f.count(old)==1;f=f.replace(old,'m.deltaAddedBytesWitness(o, rec, blob, bj, comp,witness)')
old='\t\tif err != nil {\n\t\t\tcontinue\n\t\t}\n\t\tif best == nil'
assert f.count(old)==1;f=f.replace(old,'\t\tif err != nil {\n\t\t\twitness.invalidate()\n\t\t\tcontinue\n\t\t}\n\t\tif best == nil')
old='m.deltaAddedBytes(o, &rec, blob, best.pins, comp)'
assert f.count(old)==1;f=f.replace(old,'m.deltaAddedBytesWitness(o, &rec, blob, best.pins, comp,witness)')
old='\t\t\t\tbest.rec, best.blob, best.added = &rec, blob, added\n\t\t\t}'
assert f.count(old)==1;f=f.replace(old,'\t\t\t\tbest.rec, best.blob, best.added = &rec, blob, added\n\t\t\t} else {witness.invalidate()}')
old='\treturn best\n}'
assert f.count(old)==1;f=f.replace(old,'\tif best!=nil{best.priceWitness=witness}\n\treturn best\n}')
o=o[:a]+f+o[z:]
a=o.index('func (m *authMigrator) process(i int');z=o.index('func (c *authPlanCache) sketchOf',a);f=o[a:z]
old='\t\tif cached != nil {\n\t\t\t// Reprice the plan'
assert f.count(old)==1;f=f.replace(old,'\t\tif cached != nil && (len(srcs)<=1 || m.deltaWitnessMatches(o,cached.priceWitness)) {\n\t\t\t// Reprice the plan')
o=o[:a]+f+o[z:]
o=subprocess.run([os.environ.get('GOFMT','gofmt')],input=o,text=True,capture_output=True,check=True).stdout
(d/'native.patch').write_text(''.join(difflib.unified_diff(s.splitlines(True),o.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
