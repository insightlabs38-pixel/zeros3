from pathlib import Path
r=Path(__file__).resolve().parent
s=(r/'src'/'zeros3.go').read_text()
a=s.index('func lzrcDecode(')
b=s.index('\n// ---- range encoder',a)
orig=s[a:b]
orig=orig[:orig.rindex('\n}')+2]
x='''		if dist >= int(n) {
			copy(win[pos:pos+int(n)], win[pos-dist:])
		} else {
			for i := range int(n) {
				win[pos+i] = win[pos-dist+i]
			}
		}'''
assert orig.count(x)==1
checks=[]
trace=orig.replace('func lzrcDecode(', 'func ma1567TraceDecode(',1).replace('m *lzrcModel) error','m *lzrcModel, stats *[4]int) error',1)
trace=trace.replace(x,'''		stats[0]+=int(n)
		if dist < int(n) {
			stats[1]+=int(n)
			stats[2]++
			if dist==1 {stats[3]+=int(n)}
		}
'''+x)
checks.append(trace)
for mode in (1,2,3):
 branches=[]
 if mode&2:
  branches.append('''else if dist==1 && n>=8 {
			v:=uint64(win[pos-1])*0x0101010101010101
			i:=0
			for ;i+8<=int(n);i+=8{
				binary.LittleEndian.PutUint64(win[pos+i:pos+i+8],v)
			}
			for ;i<int(n);i++{win[pos+i]=byte(v)}
		}''')
 if mode&1:
  branches.append('''else if dist>0 && n>=8 {
			out:=win[pos:pos+int(n)]
			filled:=copy(out,win[pos-dist:pos])
			for filled<len(out){filled+=copy(out[filled:],out[:filled])}
		}''')
 old='\n\t\t} else {'
 assert x.count(old)==1
 edit=x.replace(old,'\n\t\t} '+' '.join(branches)+' else {')
 checks.append(orig.replace('func lzrcDecode(',f'func ma1567Decode{mode}(',1).replace(x,edit))
(r/'src'/'ma1567_generated.go').write_text('package main\nimport "encoding/binary"\n'+'\n\n'.join(checks)+'\n')
