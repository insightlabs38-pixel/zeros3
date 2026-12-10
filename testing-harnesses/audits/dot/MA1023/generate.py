from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'df6566/pristine/zeros3.go').read_text()
a=s.index('func detachedDeflateCellKey(');b=s.index('func detachedDeflateOffsets(',a);r=s[a:b]
def edit(o,n):
 global r
 assert r.count(o)==1,o
 r=r.replace(o,n)
edit('data := make([]byte, 1, 2*len(tokens)+1)','''var data []byte
 var scratch [1+5*detachedDeflateCellTokens]byte
 if ma1023Mode.Load()&1!=0&&len(tokens)<=detachedDeflateCellTokens{
  data=scratch[:1]
 }else{data=make([]byte,1,2*len(tokens)+1)}''')
edit('''	var pages [][]byte
	for _, versionMask := range slices.Sorted(maps.Keys(groups)) {''','''
 var pages [][]byte
 var reuse bytes.Buffer
 mode:=ma1023Mode.Load()
 for _,versionMask:=range slices.Sorted(maps.Keys(groups)){''')
edit('''			var coded bytes.Buffer
			w := repDFNewStreamWriter(&coded)''','''
            var fresh bytes.Buffer
            coded:=&fresh
            if mode&2!=0{reuse.Reset();coded=&reuse}
            w:=repDFNewStreamWriter(coded)''')
edit('''	packet := []byte{1}
	for _, use := range block.uses {''','''
 packet:=[]byte{1}
 var scratch []byte
 mode:=ma1023Mode.Load()
 for _,use:=range block.uses{''')
edit('''		var events []byte
		var eventCount, gap, priorDelta int''','''
        var events []byte
        if mode&4!=0{events=scratch[:0]}
        var eventCount,gap,priorDelta int''')
edit('packet = append(packet, events...)','''packet=append(packet,events...)
  if mode&4!=0{scratch=events}''')
(p/'src'/'zeros3.go').write_text(s[:a]+r+s[b:])
