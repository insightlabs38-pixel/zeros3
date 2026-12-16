from pathlib import Path
import sys
src,out,control=map(Path,sys.argv[1:])
s=src.read_text()
def one(p,a,b):
    assert p.count(a)==1,(a,p.count(a))
    return p.replace(a,b)
def part(a,b,fn):
    global s
    i=s.index(a);j=s.index(b,i+len(a));p=s[i:j];s=s[:i]+fn(p)+s[j:];return p
def parse(p):
    p=one(p,'func repPQParseRecipe(b []byte, lim repPQLimits) (*repPQRecipe, error) {','''func repPQParseRecipe(b []byte,lim repPQLimits)(*repPQRecipe,error){
        return repPQparseRecipeMembers(b,nil,false,lim)
    }

    // The structured representation has the same head and a separate
    // authenticated member list. Parse it without making a serialized copy.
    func repPQparseRecipeMembers(b []byte,members []repMember,split bool,lim repPQLimits)(*repPQRecipe,error){''')
    p=one(p,'if ndig*32 > uint64(len(b)) {','''if split && ndig!=uint64(len(members)){
        return nil,repPQrecipeErr("%d structured members, %d declared",len(members),ndig)
    }
    if !split && ndig*32 > uint64(len(b)) {''')
    p=one(p,'''if uint64(len(rest)) != 32*ndig {
		return nil, repPQrecipeErr("%d bytes after the head, %d members declared", len(rest), ndig)
	}
	out.Digests = make([]repPQID, ndig)
	for i := range out.Digests {
		copy(out.Digests[i][:], rest[32*i:])
	}''',
'''if split {
        if len(rest)!=0{return nil,repPQrecipeErr("%d bytes after the structured recipe head",len(rest))}
        out.Digests=make([]repPQID,ndig)
        for i,m:=range members {out.Digests[i]=repPQID(m.SHA)}
    } else {
        if uint64(len(rest)) != 32*ndig {
            return nil, repPQrecipeErr("%d bytes after the head, %d members declared", len(rest), ndig)
        }
        out.Digests = make([]repPQID, ndig)
        for i := range out.Digests {
            copy(out.Digests[i][:], rest[32*i:])
        }
    }''')
    return p
part('func repPQParseRecipe(', 'func repPQappendUv(',parse)
part('func (r *repPQrrd) take(', 'func (r *repPQrrd) explicit(',lambda p:one(p,
'p := r.b[r.pos : r.pos+int(n)]',
'end:=r.pos+int(n)\n\tp:=r.b[r.pos:end:end]'))

part('func repPQComponents(', 'func repPQdeltaLengths(',lambda p:one(p,'for ci := range rec.Cols {','''return repPQcomponentsParsed(rec,get,emit)
    }
    func repPQcomponentsParsed(rec *repPQRecipe,get repPQGetter,emit func(repPQID))error{
      for ci := range rec.Cols {'''))
def adapter(p):
    original=p
    p=one(p,'func repSCparquetRecipe(c *repCall) ([]byte, error)', 'func repSCparquetParsedRecipe(c *repCall) (*repPQRecipe, error)')
    p=one(p,'rec := append([]byte(nil), c.Rep.Recipe...)\n\t','')
    p=one(p,'\n\t\trec = append(rec, c.Rep.Members[i].SHA[:]...)','')
    p=one(p,'repPQParseRecipe(rec, repStructuredParquetLimits())','repPQparseRecipeMembers(c.Rep.Recipe,c.Rep.Members,true,repStructuredParquetLimits())')
    return original+one(p,'return rec, nil','return parsed, nil')
old=part('func repSCparquetRecipe(', 'func (repSCparquetDecoder) Decode(',adapter)
part('func (repSCparquetDecoder) Decode(', 'func (repSCparquetDecoder) Expand(',lambda p:one(p.replace('repSCparquetRecipe(c)','repSCparquetParsedRecipe(c)'),
'return repPQDecode(c.W, rec, func(id repPQID) ([]byte, error) { return c.structuredGet(id) }, repStructuredParquetLimits())',
'''_,err=repPQdecodeRange(c.W,rec,func(id repPQID)([]byte,error){return c.structuredGet(id)},0,rec.Size,repStructuredParquetLimits())
    return err'''))
part('func (repSCparquetDecoder) Expand(', 'func repSCReadParquetRange(',lambda p:one(p.replace('repSCparquetRecipe(c)','repSCparquetParsedRecipe(c)'),
'repPQComponents(rec, func(id repPQID) ([]byte, error) { return c.structuredGet(id) }, repStructuredParquetLimits(),',
'repPQcomponentsParsed(rec, func(id repPQID) ([]byte, error) { return c.structuredGet(id) },'))
part('func repSCParquetRangeTo(', 'type repSCsstDecoder',lambda p:one(p.replace('repSCparquetRecipe(c)','repSCparquetParsedRecipe(c)'),'return repPQDecodeRange(w, rec,','return repPQdecodeRange(w, rec,'))
out.write_text(s)
control.write_text('package main\nimport "fmt"\n'+old.replace('func repSCparquetRecipe(', 'func ma4216StockRecipe('))
