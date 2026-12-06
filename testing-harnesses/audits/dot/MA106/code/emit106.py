from pathlib import Path
import sys
source,out,mode=sys.argv[1:]
s=Path(source).read_text()
a=s.index('func repDXEncodeAt(')
z=s.index('\n// Port source',a)
enc=s[a:z]
assert 'repIXPackComp(p, streams[:])' in enc
select='ma106Mode' if mode=='matrix' else repr(mode).replace("'",'"')
flags='''
	mode := '''+select+'''
	direct := mode == "direct" || mode == "joint" || mode == "all"
	reuse := mode == "reuse" || mode == "joint" || mode == "all"
	presize := mode == "reserve" || mode == "all"
	var streamScratch [repDXnumStream][]byte
'''
enc=enc.replace('\n\tst.Payload = int(payload.Size())','\n'+flags+'\tst.Payload = int(payload.Size())')
enc=enc.replace('var streams [repDXnumStream][]byte','''var streams [repDXnumStream][]byte
		if reuse {
			streams = streamScratch
			for i := range streams { streams[i] = streams[i][:0] }
		}''')
part='''		p := make([]byte, end-start)
		if _, err := payload.ReadAt(p, int64(start)); err != nil {
			return nil, err
		}
		component := repIXPackComp(p, streams[:])'''
assert part in enc
enc=enc.replace(part,'''		var component []byte
		if direct {
			component, err = repDXPackComponentAt(payload,int64(start),end-start,&streams)
			if err != nil { return nil,err }
		} else {
'''+part.replace('component :=','component =')+'''
		}
		if reuse {
			for i, b := range streams {
				if cap(b) <= 64<<10 { streamScratch[i] = b[:0] } else { streamScratch[i] = nil }
			}
		}''')
enc=enc.replace('secs := f.Sections(w, true)','secs := f.repDXSectionsReserved(w, true, presize)')
hdr='''// repDXPackComponentAt allocates the emitted component once. The
// underlying payload read still uses the same exact range and capacity.
func repDXPackComponentAt(payload io.ReaderAt, off int64, n int, streams *[repDXnumStream][]byte) ([]byte,error) {
	total := n+repSSuvLen(uint64(n))
	for _, s := range streams { total += len(s)+repSSuvLen(uint64(len(s))) }
	c := binary.AppendUvarint(make([]byte,0,total),uint64(n))
	for _, s := range streams { c = binary.AppendUvarint(c,uint64(len(s))) }
	start := len(c)
	c = c[:start+n]
	if _,err := payload.ReadAt(c[start:start+n:start+n],off);err != nil {return nil,err}
	for _,s := range streams { c=append(c,s...) }
	return c,nil
}
'''
if mode=='matrix':hdr+='\nvar ma106Mode = "base" // isolated research selector\n'
s=s[:a]+hdr+'\n'+enc+s[z:]
a=s.index('func (f *repDXFile) Sections(');z=s.index('\n// Port source',a)
sec=s[a:z]
sec=sec.replace('func (f *repDXFile) Sections(w *repDXWalked, payload bool) []repDXSec {','''func (f *repDXFile) Sections(w *repDXWalked, payload bool) []repDXSec {
	return f.repDXSectionsReserved(w,payload,false)
}
func (f *repDXFile) repDXSectionsReserved(w *repDXWalked, payload bool, reserve bool) []repDXSec {''')
sec=sec.replace('items := map[uint16][]int{}','''items := map[uint16][]int{}
	if reserve {
		counts := make(map[uint16]int,len(f.Spans))
		for _, it := range w.Items { counts[it.Type]++ }
		counts[repDXTypeStringData]+=len(w.StrOff)
		for typ,n := range counts {if n>0{items[typ]=make([]int,0,n)}}
	}''')
sec=sec.replace('var out []repDXSec','''var out []repDXSec
	if reserve {out=make([]repDXSec,0,len(f.Spans))}''')
sec=sec.replace('sc.Items = nil','''sc.Items = nil
			if reserve {sc.Items=make([]int,0,1+int((sp.Len-1)/rw))}''')
s=s[:a]+sec+s[z:]
Path(out).write_text(s)
