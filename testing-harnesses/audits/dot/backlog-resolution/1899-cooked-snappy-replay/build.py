import pathlib,sys
s=pathlib.Path(sys.argv[1]).read_text();d=pathlib.Path(sys.argv[2]);a=s.index('func repSNUnmarshal(');z=s.index('// Port source: zeros3-z3/snappyz3/snappy.go\nfunc repSNcheckCopyForm',a);v=s[a:z]
v=v.replace('func repSNUnmarshal(b []byte, decodedLen int64, lim repSNLimits) ([]repSNCmd, error) {','func walkSN1899(b []byte, decodedLen int64, lim repSNLimits, visit func(repSNCmd) error) error {').replace('return nil, ', 'return ').replace('var cmds []repSNCmd','count:=0').replace('len(cmds) >= lim.MaxCommands','count >= lim.MaxCommands').replace('cmds = append(cmds, c)','count++;if err:=visit(c);err!=nil{return err}').replace('return cmds, nil','return nil')
assert v.count('visit(c)')==1 and 'cmds' not in v
(d/'standalone'/'walk_test.go').write_text('package main\nimport("encoding/binary";"fmt";"bytes")\n'+v+'''
// Pass1 checks the complete original command grammar before any output or
// child-copy validation. It also computes exact wire bytes on checked values.
func replayCooked1899(recipe,child []byte,lim repSNLimits)([]byte,error){
 size:=int64(repSNuvLen(uint64(len(child))))
 e:=walkSN1899(recipe,int64(len(child)),lim,func(c repSNCmd)error{
  switch c.Kind{case repSNLiteral:size+=int64(c.Len)+1+int64(c.Form);case repSNCopy1:size+=2;case repSNCopy2:size+=3;case repSNCopy4:size+=5};return nil})
 if e!=nil{return nil,e}
 if size>int64(int(^uint(0)>>1)){return nil,repSNErrLimit}
 out:=binary.AppendUvarint(make([]byte,0,int(size)),uint64(len(child)));pos,i:=0,0
 e=walkSN1899(recipe,int64(len(child)),lim,func(c repSNCmd)error{
  end:=pos+int(c.Len)
  switch c.Kind{
  case repSNLiteral:
    n:=c.Len-1
    if c.Form==0{out=append(out,byte(n)<<2)}else{out=append(out,byte(59+c.Form)<<2);for k:=0;k<int(c.Form);k++{out=append(out,byte(n>>(8*k)))}}
    out=append(out,child[pos:end]...)
  default:
    if c.Off==0||uint64(c.Off)>uint64(pos){return fmt.Errorf("%w: command %d offset %d at %d",repSNErrMismatch,i,c.Off,pos)}
    if !bytes.Equal(child[pos:end],child[pos-int(c.Off):end-int(c.Off)]){
      for k:=pos;k<end;k++{if child[k]!=child[k-int(c.Off)]{return fmt.Errorf("%w: command %d copy differs from the child at %d",repSNErrMismatch,i,k)}}
    }
    switch c.Kind{case repSNCopy1:out=append(out,byte(c.Off>>8)<<5|byte(c.Len-4)<<2|1,byte(c.Off));case repSNCopy2:out=append(out,byte(c.Len-1)<<2|2);out=binary.LittleEndian.AppendUint16(out,uint16(c.Off));case repSNCopy4:out=append(out,byte(c.Len-1)<<2|3);out=binary.LittleEndian.AppendUint32(out,c.Off)}
  };pos=end;i++;return nil
 })
 if e!=nil{return nil,e};if pos!=len(child)||int64(len(out))!=size{return nil,repSNErrMismatch};return out,nil
}
''')
