from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def rep(a,b):
 global s
 assert s.count(a)==1,(a[:100],s.count(a));s=s.replace(a,b)
rep('type repPQColumn struct {','''// Exact optional LogicalType union tag for a schema path component.
// State 0 absent, 1 a single typed union member, 2 ambiguous annotation.
// VariantVersion is the optional signed i8 in VariantType; nil is distinct.
type repPQLogicalMark struct {
 ID int16
 State uint8
 Version int8
 HasVersion bool
}
type repPQColumn struct {''')
rep('PathIDs        []repPQFieldID // same path cardinality; nil when all IDs absent','PathIDs        []repPQFieldID // same path cardinality; nil when all IDs absent\n PathLogical []repPQLogicalMark // full group/leaf ancestry; nil when absent')
rep('fieldID                      repPQFieldID','fieldID                      repPQFieldID\n logicalMark repPQLogicalMark')
old='''case id == 10 && t == repTCStruct:
			err = r.Struct(func(uid int16, ut repTCType) error {
				if n, ok := repPQlogicalNames[uid]; ok && e.logical == "" {
					e.logical = n
				}
				return r.Skip(ut)
			})'''
new='''case id == 10:
            previous:=e.logicalMark.State!=0
            if t!=repTCStruct{e.logicalMark=repPQLogicalMark{State:2};err=r.Skip(t);break}
            var mark repPQLogicalMark
            count:=0
            err = r.Struct(func(uid int16, ut repTCType) error {
                // Preserve incumbent scalar interpretation exactly.
                if n, ok := repPQlogicalNames[uid]; ok && e.logical == "" { e.logical = n }
                count++
                if count!=1||ut!=repTCStruct{mark=repPQLogicalMark{State:2};return r.Skip(ut)}
                mark=repPQLogicalMark{ID:uid,State:1}
                if uid!=16{return r.Skip(ut)}
                seen:=false
                return r.Struct(func(id int16,t repTCType)error{
                    if id!=1{return r.Skip(t)}
                    if seen||t!=repTCByte{seen=true;mark.State=2;mark.HasVersion=false;mark.Version=0;return r.Skip(t)}
                    seen=true;v,e:=r.Byte();if e!=nil{return e};mark.Version=v;mark.HasVersion=true;return nil
                })
            })
            if previous||count!=1{mark=repPQLogicalMark{State:2}}
            e.logicalMark=mark'''
rep(old,new)
rep('var pathIDs []repPQFieldID','var pathIDs []repPQFieldID\n var pathLogical []repPQLogicalMark')
rep('pathIDs = pathIDs[:len(pathIDs)-1]','pathIDs = pathIDs[:len(pathIDs)-1]\n pathLogical=pathLogical[:len(pathLogical)-1]')
rep('pathIDs = append(pathIDs, e.fieldID)','pathIDs = append(pathIDs, e.fieldID)\n pathLogical=append(pathLogical,e.logicalMark)')
rep('f.Columns = append(f.Columns, repPQColumn{Path: p, PathIDs: ids,','''var logical []repPQLogicalMark
 if e.logicalMark.State!=0||slices.ContainsFunc(pathLogical,func(x repPQLogicalMark)bool{return x.State!=0}){
 logical=append(append(make([]repPQLogicalMark,0,len(pathLogical)+1),pathLogical...),e.logicalMark)
 }
 f.Columns = append(f.Columns, repPQColumn{Path: p, PathIDs: ids,PathLogical:logical,''')
Path(sys.argv[2]).write_text(s)
