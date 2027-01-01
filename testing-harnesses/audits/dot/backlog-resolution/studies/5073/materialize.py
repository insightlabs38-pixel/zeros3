from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def rep(a,b):
 global s
 assert s.count(a)==1,(a[:100],s.count(a));s=s.replace(a,b)
rep('type repPQColumn struct {','''// One path component's optional Parquet SchemaElement.field_id. State 0
// is missing, 1 an exact signed i32, 2 an ambiguous duplicate/wrong type.
// Generic readers retain opaque geometry; field-ID consumers must require state 1.
type repPQFieldID struct { ID int32; State uint8 }
type repPQColumn struct {''')
rep('Path           []string\n\tName           string\n\tPhys           int','Path           []string\n PathIDs []repPQFieldID // same path cardinality; nil when all IDs absent\n\tName           string\n\tPhys           int')
rep('hasType, hasRep              bool\n}', 'hasType, hasRep              bool\n fieldID repPQFieldID\n}')
rep('case id == 6 && t == repTCI32:\n\t\t\te.conv, err = r.I32()\n\t\tcase id == 10 && t == repTCStruct:', '''case id == 6 && t == repTCI32:
 e.conv, err = r.I32()
 case id==9:
 if t==repTCI32{
  idv,e2:=r.I32();err=e2
  if e.fieldID.State==0{e.fieldID=repPQFieldID{ID:idv,State:1}}else{e.fieldID=repPQFieldID{State:2}}
 }else{e.fieldID=repPQFieldID{State:2};err=r.Skip(t)}
 case id == 10 && t == repTCStruct:''')
rep('var path []string // names of the open groups: len(path) == len(stack)-1','var path []string // names of the open groups: len(path) == len(stack)-1\n var pathIDs []repPQFieldID')
rep('path = path[:len(path)-1]\n\t\t}', 'path = path[:len(path)-1]\n pathIDs=pathIDs[:len(pathIDs)-1]\n\t\t}')
rep('path = append(path, e.name)\n\t\t\tcontinue','path = append(path, e.name)\n pathIDs=append(pathIDs,e.fieldID)\n\t\t\tcontinue')
rep('p := append(append([]string(nil), path...), e.name)\n\t\tf.Columns = append(f.Columns, repPQColumn{Path: p,','''p := append(append([]string(nil), path...), e.name)
 var ids []repPQFieldID
 if e.fieldID.State!=0||slices.ContainsFunc(pathIDs,func(x repPQFieldID)bool{return x.State!=0}){
  ids=append(append(make([]repPQFieldID,0,len(pathIDs)+1),pathIDs...),e.fieldID)
 }
 f.Columns = append(f.Columns, repPQColumn{Path: p,PathIDs:ids,''')
Path(sys.argv[2]).write_text(s)
