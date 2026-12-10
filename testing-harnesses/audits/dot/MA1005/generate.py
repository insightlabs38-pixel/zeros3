from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'df6566/pristine/zeros3.go').read_text()
a=s.index('func bitPatchRead(')
b=s.index('type translateSourceBlock',a)
r=s[a:b]
def edit(o,n):
 global r
 assert r.count(o)==1,o
 r=r.replace(o,n)
edit('cache := make([][]byte, sourceCount)','''mode:=ma1005Mode.Load()
 var cache [][]byte
 var sparse map[int][]byte
 if mode&1!=0&&sourceCount>256&&n<=2*bitPatchFrameSize{
  sparse=make(map[int][]byte)
 }else{cache=make([][]byte,sourceCount)}''')
edit('data := cache[i]','''var data []byte
 if sparse!=nil{data=sparse[i]}else{data=cache[i]}''')
edit('cache[i] = loaded','''ma1005SourceRead.Add(1)
 ma1005SourceBytes.Add(m.Size)
 if sparse!=nil{sparse[i]=loaded}else{cache[i]=loaded}''')
edit('joined = append(joined, portion...)','''if joined==nil&&mode&2!=0{joined=make([]byte,0,need)}
 joined=append(joined,portion...)''')
edit('''		for i := range length {
			out = append(out, source[i]>>shift|source[i+1]<<(8-shift))
		}''','''
        if ma1005Mode.Load()&4==0{
         for i:=range length{out=append(out,source[i]>>shift|source[i+1]<<(8-shift))}
        }else{
         first:=len(out)
         out=out[:first+length]
         dst:=out[first:]
         i:=0
         for ;i+8<=len(dst);i+=8{
          hi:=uint64(source[i+8])<<(64-shift)
          lo:=binary.LittleEndian.Uint64(source[i:])>>shift
          binary.LittleEndian.PutUint64(dst[i:],lo|hi)
         }
         for ;i<len(dst);i++{dst[i]=source[i]>>shift|source[i+1]<<(8-shift)}
        }''')
(p/'src'/'zeros3.go').write_text(s[:a]+r+s[b:])
