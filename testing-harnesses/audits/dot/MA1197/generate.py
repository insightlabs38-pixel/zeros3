from pathlib import Path
p=Path(__file__).resolve().parent/'src/zeros3.go'
s=p.read_text()
old='''	buf := make([]byte, len(data)+8)
	copy(buf, data)
	copy(buf[len(data):], remoteDiskMagic)
	binary.LittleEndian.PutUint32(buf[len(data)+4:], remoteDiskCRC(idx, data))
	if _, err := fh.WriteAt(buf, idx*c.slot()); err != nil {
		return
	}'''
assert s.count(old)==1
s=s.replace(old,'''	if ma1197Stack.Load()&&len(data)<=16<<10{
  if ma1197WriteStack(fh,idx,c.slot(),data)!=nil{return}
 }else{
'''+old+'''
 }''',1)
s+='''
//go:noinline
func ma1197WriteStack(fh *os.File,idx,slot int64,data []byte)error{
 var frame [(16<<10)+8]byte
 buf:=frame[:len(data)+8]
 copy(buf,data)
 copy(buf[len(data):],remoteDiskMagic)
 binary.LittleEndian.PutUint32(buf[len(data)+4:],remoteDiskCRC(idx,data))
 _,err:=fh.WriteAt(buf,idx*slot)
 return err
}
'''
p.write_text(s)
