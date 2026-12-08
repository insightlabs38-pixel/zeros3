from pathlib import Path
from sys import argv
s=Path(argv[1]).read_text().replace('MA682','MA690').replace('newTestPlanPack682','newTestPlanPack690')
s=s.replace('"bytes"','"bytes"\n"syscall"\n"encoding/hex"\n"encoding/binary"')
a='read, counts, closePack := newTestPlanPack690(t, seed.pc.dir)'
assert s.count(a)==1
s=s.replace(a,'read, counts, closePack, packBytes, looseBytes := newTestPlanPack690(t, seed.pc.dir, os.Getenv("MA690_MODE")=="migrated")')
s=s.replace('os.Getenv("MA690_MODE") == "packed"','os.Getenv("MA690_MODE") == "migrated"')
s=s.replace('packed_reads=%d exact=true','packed_reads=%d loose_bytes=%d packed_bytes=%d exact=true')
s=s.replace('counts.Load())','counts.Load(),looseBytes,packBytes)')
a='func newTestPlanPack690(t *testing.T, src string) (func(string) ([]byte, error), *atomic.Int64, func()) {'
assert s.count(a)==1
s=s.replace(a,'''func newTestPlanPack690(t *testing.T, src string, migrate bool) (func(string) ([]byte, error), *atomic.Int64, func(),int64,int64) {''')
a='var hits atomic.Int64'
assert s.count(a)==1
s=s.replace(a,'''var index bytes.Buffer
    names:=make([]string,0,len(spans))
    for n:=range spans {names=append(names,n)}
    slices.Sort(names)
    var loose int64
    for _,n:=range names {
        raw,e:=hex.DecodeString(n[1:]);mustOK(t,e)
        index.WriteByte(n[0]);index.Write(raw)
        l:=spans[n]
        mustOK(t,binary.Write(&index,binary.LittleEndian,uint32(l.part)))
        mustOK(t,binary.Write(&index,binary.LittleEndian,uint64(l.off)))
        mustOK(t,binary.Write(&index,binary.LittleEndian,uint32(l.n)))
        if migrate {mustOK(t,os.Remove(filepath.Join(src,n)))}
    }
    mustOK(t,os.WriteFile(filepath.Join(root,"index"),index.Bytes(),0600))
    check,e:=os.ReadFile(filepath.Join(root,"index"));mustOK(t,e)
    indexMap:=map[string]location{}
    const stride=49
    if len(check)%stride!=0 {t.Fatal("wrong packed index width")}
    for i:=0;i<len(check);i+=stride {
        item:=check[i:i+stride]
        n:=string(item[:1])+hex.EncodeToString(item[1:33])
        j:=int(binary.LittleEndian.Uint32(item[33:]));off:=int64(binary.LittleEndian.Uint64(item[37:]));size:=int(binary.LittleEndian.Uint32(item[45:]))
        if j<0||j>=len(fds)||size<=0||off<0 {t.Fatal("packed span geometry")}
        st,e:=fds[j].Stat();mustOK(t,e)
        if off>st.Size()||int64(size)>st.Size()-off {t.Fatal("packed span out of bounds")}
        if l:=(location{j,off,size});l!=spans[n] {t.Fatal("serialized index mismatch")}
        indexMap[n]=location{j,off,size}
    }
    collect:=func(dir string)int64{
        paths,e:=os.ReadDir(dir);mustOK(t,e)
        var blocks int64
        for _,n:=range paths {info,e:=n.Info();mustOK(t,e);blocks+=info.Sys().(*syscall.Stat_t).Blocks*512}
        return blocks
    }
    loose=collect(src)
    packBytes:=collect(root)
    var hits atomic.Int64''')
s=s.replace('l, ok := spans[filepath.Base(path)]','l, ok := indexMap[filepath.Base(path)]')
a='''\t\tfor _, f := range fds {
\t\t\tmustOK(t, f.Close())
\t\t}
\t}
}'''
assert s.count(a)==1
s=s.replace(a,'''\t\tfor _, f := range fds {
\t\t\tmustOK(t, f.Close())
\t\t}
\t}, packBytes,loose
}''')
Path(argv[2]).write_text(s)
