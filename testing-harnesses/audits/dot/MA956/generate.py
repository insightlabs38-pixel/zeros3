from pathlib import Path
p = Path(__file__).resolve().parent
s = (p.parent/'ma879/pristine/zeros3.go').read_text()
q = (p.parent/'ma954/src/ma954_test.go').read_text().replace('MA954','MA956').replace('ma954','ma956')
a=s.index('func zipReadRange('); b=s.index('// 16e4. Grouped authority',a); r=s[a:b]
def change(o,n):
 global r
 assert r.count(o)==1,o
 r=r.replace(o,n)
change('var plain io.ReaderAt = body','base := &ma956Reads{r:body, calls:&ma956BodyCalls, ask:&ma956BodyBytes}\n var plain io.ReaderAt = base\n mode:=ma956Mode.Load()')
change('plain = &zipAhead{ra: body, size: last.plain + last.plainLen} // never past what the range replays','bound:=last.plain+last.plainLen\n if last.kind==zipSegStored && last.plainLen>=256<<10 {bound=last.plain+min(last.plainLen,end-last.out)}\n plain=&zipAhead{ra:base,size:bound}')
change('for hi < j && (hi == lo || batch+segs[hi].plainLen < zipAheadBytes && hi-lo < 256) {\n\t\t\tbatch += segs[hi].plainLen','for hi < j {\n sz:=segs[hi].plainLen\n if mode==2&&segs[hi].kind==zipSegStored {x:=&segs[hi];sz=min(end,x.out+x.outLen)-max(off,x.out)}\n if hi!=lo&&(batch+sz>=zipAheadBytes||hi-lo>=256){break}\n batch+=sz')
change('za.ReadAt(one[:], segs[lo].plain) // load the batch\x27s span before its workers start','start:=segs[lo].plain\n if mode!=0&&lo==i&&segs[lo].kind==zipSegStored {start+=max(0,off-segs[lo].out)}\n if start<za.size {za.ReadAt(one[:],start)}')
def patch(o,n):
 global q
 assert q.count(o)==1,o
 q=q.replace(o,n)
patch('mustOK(t, z.Close())','''for ix:=range 10{
    w,e:=z.CreateHeader(&zip.FileHeader{Name:fmt.Sprintf("proof-leaf-%02d",ix),Method:zip.Deflate})
    mustOK(t,e)
    _,e=w.Write(plain[ix*2048:ix*2048+8192])
    mustOK(t,e)
 }
 mustOK(t, z.Close())''')
patch('[]int{64 << 10, 8 << 20}','[]int{64 << 10, 12 << 20}')
patch('for _, arm := range []int{0, 2}', 'for _, arm := range []int{0, 1, 2}')
patch('{"raw-directory", int64(len(data) - 42), 37}', '''{"stored-tail-many", stored[1].out+stored[1].outLen-4096, deflate[8].out+deflate[8].outLen-(stored[1].out+stored[1].outLen-4096)},
                {"deflate-first-many", deflate[0].out+103, deflate[8].out+deflate[8].outLen-(deflate[0].out+103)},
                {"raw-directory", int64(len(data) - 42), 37}''')
patch('for j := range 2 {\n\t\t\t\t\t\tarm := 2 * ((round + j) % 2)', 'for j := range 3 {\n arm := (round+j)%3')
(p/'src/zeros3.go').write_text(s[:a]+r+s[b:])
(p/'src/ma956_test.go').write_text(q)
