from pathlib import Path
import sys
src=Path(sys.argv[1]).read_text()
ref=Path('studies/5046/reference_test.go').read_text()
start=ref.index('func pathIndices5046(');stop=ref.index('func visitPositionPaths5046(')
code=ref[start:stop].replace('pathIndices5046','tablePathIndices').replace('plainPaths5046','tablePlainPaths')
a=ref.index('var dict [][]byte',stop); b=ref.index('\n\t\tif e != nil {\n\t\t\treturn e\n\t\t}\n\t\tif rows-start',a)
pages=ref[a:b].replace('e = f.Pages(r, chunk,','var e error; e = f.Pages(r, chunk,').replace('pathIndices5046','tablePathIndices').replace('plainPaths5046','tablePlainPaths').replace('return pqRefuse("path encoding %d is not handled by the bounded reference", p.Enc)','return errTablePathRunFallback')
pages=pages.replace("bytes.Clone(x)", "x")
pages=pages.replace('if p.Type == repPQPageDict {\n\t\t\t\tif dict != nil || (p.Enc != repPQEncPlain && p.Enc != repPQEncPlainDict) {\n\t\t\t\t\treturn errPQDamaged\n\t\t\t\t}', 'if p.Type == repPQPageDict {\n\t\t\t\tif dict != nil || (p.Enc != repPQEncPlain && p.Enc != repPQEncPlainDict) {\n\t\t\t\t\treturn errTablePathRunFallback\n\t\t\t\t}\n\t\t\t\tif int64(len(b)) > lim.MaxDict { return errPQDamaged }')
helper='''// tablePathRuns avoids expanding repeated required path values while retaining
// the existing decoded-column budget and complete page/row validation.
var errTablePathRunFallback = errors.New("position path run encoding needs ordinary reader")
type tablePathRun struct {
 path string
 count int
}
func tablePathRuns(r io.ReaderAt, f *repPQFile, chunk *repPQChunk) ([]tablePathRun,error) {
 lim := repStructuredParquetLimits()
 var runs []tablePathRun
 maxRuns := int(min(int64(65536),max(int64(1024),chunk.NumValues/4)))
 var rows, charged int64
 push := func(v []byte,n int64) error {
  if n <= 0 || n > chunk.NumValues-rows || int64(len(v)+4) > (pqFlatMax-charged)/n { return errPQDamaged }
  charged += int64(len(v)+4)*n
  if len(runs)>0 && runs[len(runs)-1].path==string(v) { runs[len(runs)-1].count+=int(n) } else { if len(runs) >= maxRuns { return errTablePathRunFallback }; runs=append(runs,tablePathRun{string(v),int(n)}) }
  rows+=n
  return nil
 }
''' +pages+'''
 if e != nil { return nil,e }
 if rows != chunk.NumValues { return nil,errPQDamaged }
 return runs,nil
}
'''
# Scoped run helper is used only for required flat paths; other columns use
# unchanged ordinary decoder. Explicit unsupported encoding falls back without
# publishing a partially decoded selection; callback order and grouping stay.
old=src[src.index('func tableReadPositions('):src.index('// tableWritePositions',src.index('func tableReadPositions('))]
new=old.replace('var cols [2]*pqFlat','''if f.Columns[fp].MaxDef == 0 && f.Columns[fp].MaxRep == 0 && f.RowGroups[g].Chunks[fp].DictOff > 0 && f.RowGroups[g].Chunks[fp].NumValues >= 4096 {
            runs, pathErr := tablePathRuns(r,f,&f.RowGroups[g].Chunks[fp])
            if pathErr == nil {
                pos, err := pqDecodeFlat(r,f,&f.RowGroups[g].Chunks[ps])
                if err != nil { return nil,err }
                if pos.defs != nil && slices.ContainsFunc(pos.defs,func(d uint8)bool{return int(d)!=pos.spec.MaxDef}) { return nil,tableErr("a position delete file with nulls") }
                var rows int
                for _, run := range runs { rows += run.count }
                if rows != pos.rows { return nil,errPQDamaged }
                at := 0
                for _, run := range runs {
                    if of == nil || of(run.path) {
                        for j:=at;j<at+run.count;j++ { out=append(out,tablePosition{run.path,int64(binary.LittleEndian.Uint64(pos.vals.at(j)))}) }
                    }
                    at += run.count
                }
                continue
            }
            if !errors.Is(pathErr,errTablePathRunFallback) { return nil,pathErr }
        }
        var cols [2]*pqFlat''')
assert new!=old and src.count(old)==1
src=src.replace(old,code+helper+'\n'+new)
Path(sys.argv[2]).write_text(src)
