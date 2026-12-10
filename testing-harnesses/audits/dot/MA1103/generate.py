from pathlib import Path
p=Path(__file__).resolve().parent
r=p.parent
s=(r/'ma1099/src/zeros3.go').read_text()
a=(r/'ma1099/compact_test.go').read_text()
b=(r/'ma1099/charge_test.go').read_text()
units=a[a.index('type ma1099Seg struct'):a.index('type ma1099Compact struct')]
units+=a[a.index('func ma1099Pack('):a.index('func ma1099View(')]
units+=b[b.index('var ma1099TypeSizes ='):]
units=units.replace('fmt.Errorf("segment field too wide")','errRepPQCompactProjection').replace('fmt.Errorf("invalid width")','errRepPQCompactProjection')
units+='''
var errRepPQCompactProjection=errors.New("parquet compact metadata projection limit")
func repSCParquetRangePlan(c *repCall)(*repPQRecipe,error){
    if rc:=c.env.Cache;rc!=nil&&!c.env.noVerify {
        if hit,ok:=rc.getDerived(c.ID).(*repPQRecipe);ok&&hit.compactSegs!=nil {
            return hit,nil
        }
        raw,r,err:=repSCparseParquetLayout(c,true)
        if err==nil {
            rc.putDerived(c.ID,r,repPQRetainedCharge(r,raw)+4096)
            return r,nil
        }
        if !errors.Is(err,errRepPQCompactProjection){return nil,err}
        // A future wire layout outside compact field sizes retains full replay.
    }
    _,r,err:=repSCparseParquetRecipe(c)
    return r,err
}
'''
subs={
 "ma1099Slim":"compactSegs","ma1099Seg":"repPQCompactSeg","ma1099Pack":"repPQProjectSegment",
 "ma1099Count":"segmentCount","ma1099At":"segmentAt","ma1099Off":"segmentOff","ma1099End":"segmentEnd",
 "ma1099ParseKind":"repPQParseRecipeLayout","ma1099ParseNative":"repSCparseParquetLayout",
 "ma1099Typed":"repSCParquetRangePlan","ma1099TypeSizes":"repPQChargeSizes","ma1099StaticCharge":"repPQRetainedCharge",
}
a=s.index('type repPQRecipe struct')
s=s[:a]+units+'\n'+s[a:]
for x,y in subs.items():s=s.replace(x,y)
assert 'ma1099' not in s
(p/'src'/'zeros3.go').write_text(s)
