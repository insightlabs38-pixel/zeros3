from pathlib import Path
import sys
src,mode,dest=sys.argv[1:]
s=Path(src).read_text()
def only(old,new):
 global s
 if s.count(old)!=1:raise ValueError((mode,s.count(old),old[:80]))
 s=s.replace(old,new)
if mode in ('table','all'):
 a=s.index('func (b *repCLBody) walkCode(d []byte, strict bool) bool {')
 z=s.index('\n// Port source:',a)
 s=s[:a]+'''type repCLstep struct { n int8; cls uint8 }

var repCLstep1 [256]repCLstep
var repCLstep2 [32]repCLstep

func repCLstepOf(o repCLopd) repCLstep {
 switch o {
 case repCLoNone: return repCLstep{}
 case repCLoI1, repCLoU1: return repCLstep{n:1}
 case repCLoU2: return repCLstep{n:2}
 case repCLoI4, repCLoR4, repCLoBr4: return repCLstep{n:4}
 case repCLoI8, repCLoR8: return repCLstep{n:8}
 case repCLoSwitch: return repCLstep{n:-2}
 case repCLoMethod: return repCLstep{4,repCLTkMethod}
 case repCLoField: return repCLstep{4,repCLTkField}
 case repCLoType: return repCLstep{4,repCLTkType}
 case repCLoSig: return repCLstep{4,repCLTkSig}
 case repCLoString: return repCLstep{4,repCLTkString}
 case repCLoTok: return repCLstep{4,repCLTkAny}
 default: return repCLstep{n:-1}
 }
}

func init() {
 for i,o:=range repCLopd1 {repCLstep1[i]=repCLstepOf(o)}
 for i,o:=range repCLopd2 {repCLstep2[i]=repCLstepOf(o)}
}

func (b *repCLBody) walkCode(d []byte, strict bool) bool {
 code:=d[b.CodeOff:b.CodeOff+int64(b.CodeLen)]
 for p:=0;p<len(code);{
  op:=code[p];p++
  step:=repCLstep1[op]
  if op==0xfe {
   if p==len(code)||code[p]>=32{return false}
   step=repCLstep2[code[p]];p++
  }
  if step.n==0 {continue}
  sz:=int(step.n)
  if sz<0 {
   if sz!=-2||len(code)-p<4{return false}
   count:=binary.LittleEndian.Uint32(code[p:])
   if uint64(count)>uint64((len(code)-p-4)/4){return false}
   sz=4+4*int(count)
  }
  if sz>len(code)-p{return false}
  if step.cls!=0 {
   v:=binary.LittleEndian.Uint32(code[p:])
   if strict&&!repCLvalidTok(v,step.cls){return false}
   b.Toks=append(b.Toks,repCLTokSlot{b.CodeOff+int64(p),step.cls,v})
  }
  p+=sz
 }
 return true
}
''' +s[z:]
if mode in ('tokens','all'):
 a=s.index('func (b *repCLBody) walkCode(')
 z=s.index('\n// Port source:',a)
 h=s[a:z]
 off='b.CodeOff+int64(p)' if mode=='all' else 'p'
 cls='step.cls' if mode=='all' else 'cls'
 old=f'b.Toks = append(b.Toks, repCLTokSlot{{{off}, {cls}, v}})' if mode=='tokens' else f'b.Toks=append(b.Toks,repCLTokSlot{{{off},{cls},v}})'
 new=f'''tok := repCLTokSlot{{{off},{cls},v}}
   if !batching {{b.Toks=append(b.Toks,tok)}} else if used<len(tiny) {{tiny[used]=tok;used++}} else {{
    next:=make([]repCLTokSlot,used,2*len(tiny))
    copy(next,tiny[:]);b.Toks=append(next,tok);batching=false
   }}'''
 assert h.count(old)==1,old
 h=h.replace(old,new)
 h=h.replace('strict bool) bool {','''strict bool) bool {
 var tiny [4]repCLTokSlot
 used:=0
 batching:=len(b.Toks)==0
 defer func(){if batching && used!=0 {b.Toks=append(b.Toks,tiny[:used]...)}}()
 ''',1)
 s=s[:a]+h+s[z:]
if mode in ('clauses','all'):
 old='\t\t\t\t\tb.Clauses = append(b.Clauses, c)'
 only(old,'''                    if len(b.Clauses)==0 && cap(b.Clauses)==0 {
                     if hint:=min(128,int((size-4)/esz));hint>1{b.Clauses=make([]repCLClause,0,hint)}
                    }
'''+old)
if mode=='mask':
 a=s.index('func repCLvalidTok(')
 z=s.index('\n// Port source:',a)
 s=s[:a]+'''var repCLtokMasks=[7]uint64{
 repCLTkSig:1<<0x11,
 repCLTkMethod:1<<repCLTMethodDef|1<<repCLTMemberRef|1<<repCLTMethodSpec,
 repCLTkField:1<<repCLTField|1<<repCLTMemberRef,
 repCLTkType:1<<repCLTTypeDef|1<<repCLTTypeRef|1<<repCLTTypeSpec,
 repCLTkAny:1<<repCLTTypeDef|1<<repCLTTypeRef|1<<repCLTTypeSpec|1<<repCLTField|1<<repCLTMethodDef|1<<repCLTMemberRef|1<<repCLTMethodSpec,
}
func repCLvalidTok(v uint32,class uint8) bool{
 t:=v>>24
 if class==repCLTkString{return t==0x70}
 return class<uint8(len(repCLtokMasks)) && v&0xffffff!=0 && (repCLtokMasks[class]>>t)&1!=0
}
''' +s[z:]
Path(dest).write_text(s)
