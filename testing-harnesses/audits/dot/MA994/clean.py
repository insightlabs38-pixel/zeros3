from pathlib import Path
p=Path(__file__).resolve().parent
base=(p.parent/'df6566/pristine/zeros3.go').read_text()
start=base.index('type exeTables struct {')
end=base.index('// 16e6. Verified decoded-window cache',start)
s=base[start:end]
def edit(old,new):
 global s
 assert s.count(old)==1,old
 s=s.replace(old,new)
edit('\thashes   []exeUnit // address order (the unit table of the canonical stream)\n','')
edit(', hashes: im.units','')
edit('func exeParseUnits(b []byte) ([]exeUnit, map[uint32]uint64, error) {','''func exeParseUnits(b []byte) ([]exeUnit, map[uint32]uint64, error) {
 return exeParseUnitsMode(b,true)
}

// exeParseUnitsMode validates all rows and builds the replay lookup. Only callers
// that need the canonical address-ordered listing allocate its second copy.
func exeParseUnitsMode(b []byte, keepOrder bool) ([]exeUnit, map[uint32]uint64, error) {''')
edit('units := make([]exeUnit, 0, n)','var units []exeUnit\n if keepOrder { units=make([]exeUnit,0,n) }')
edit('units = append(units, exeUnit{va, h})','if keepOrder { units=append(units,exeUnit{va,h}) }')
edit('if t.hashes, t.units, err = exeParseUnits(ub); err != nil {','if _, t.units, err = exeParseUnitsMode(ub, false); err != nil {')
(p/'source'/'zeros3.go').write_text(base[:start]+s+base[end:])
