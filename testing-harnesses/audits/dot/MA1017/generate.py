from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'df6566/pristine/zeros3.go').read_text()
a=s.index('func translateReplayFrameMode(');b=s.index('func splitTranslationGzip(',a);r=s[a:b]
def edit(o,n):
 global r
 assert r.count(o)==1,o
 r=r.replace(o,n)
args='data []byte, f translateFrame, tables []translateSourceBlock, load func(int, int) ([]byte, error), mode byte'
edit('func translateReplayFrameMode('+args+') ([]byte, error) {','''type ma1017TablePair struct{l,d *repDFdecoder}
func translateReplayFrameMode('''+args+''')([]byte,error){
 return ma1017Replay(data,f,tables,load,mode,nil)
}
func ma1017Replay('''+args+''',shared map[int]ma1017TablePair)([]byte,error){''')
edit('''	var out bytes.Buffer
	start := f.Start % 8''','''
 var out bytes.Buffer
 if ma1017Mode.Load()&1!=0{out.Grow((f.End+7)/8-f.Start/8)}
 start:=f.Start%8''')
edit('''	type tablePair struct{ l, d *repDFdecoder }
	cached := map[int]tablePair{}''','''cached:=map[int]ma1017TablePair{}''')
edit('''		pair, ok := cached[index]
		if !ok {''','''
        pair,ok:=cached[index]
        if !ok&&shared!=nil{pair,ok=shared[index]}
        if !ok{''')
edit('''			pair = tablePair{l, d}
			cached[index] = pair''','''
         ma1017Decoders.Add(1)
         pair=ma1017TablePair{l,d}
         cached[index]=pair
         if shared!=nil&&len(shared)<16{shared[index]=pair}''')
edit('''	prior := 0
	for _, f := range m.Frames {''','''
 var shared map[int]ma1017TablePair
 if ma1017Mode.Load()&2!=0{shared=make(map[int]ma1017TablePair)}
 prior:=0
 for _,f:=range m.Frames{''')
edit('output, err := translateReplayFrameMode(program, f, m.SourceTables, load, p.mode)','output, err := ma1017Replay(program, f, m.SourceTables, load, p.mode, shared)')
edit('''		offsetBytes(from, output, true)''','''
        if ma1017Mode.Load()&4==0{
         offsetBytes(from,output,true)
        }else{
         lo,hi:=max(from,start),min(from+len(output),start+length)
         if lo<hi&&f.Start%8!=0&&lo==from{out[lo-start]|=output[lo-from];lo++}
         if lo<hi&&f.End%8!=0&&hi==from+len(output){hi--;out[hi-start]|=output[hi-from]}
         if lo<hi{copy(out[lo-start:hi-start],output[lo-from:hi-from])}
        }''')
edit('''	return out, work, nil
}''','''
 ma1017Work.Add(work)
 return out,work,nil
}''')
(p/'src'/'zeros3.go').write_text(s[:a]+r+s[b:])
