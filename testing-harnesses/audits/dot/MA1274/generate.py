from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1226/receipt_test.go').read_text().replace('ma1226','ma1274').replace('MA1226IndexBuildPortfolio','MA1274SnapshotBuilder')
a=s.index('func TestMA1274SnapshotBuilder')
s=s[:a]+'''type ma1274At struct{io.ReaderAt;n int64}
func(a *ma1274At)ReadAt(p []byte,off int64)(int,error){n,e:=a.ReaderAt.ReadAt(p,off);a.n+=int64(n);return n,e}

'''+s[a:]
s=s.replace('type pack struct{f *os.File;info packInfo}','type pack struct{f *os.File;info packInfo;snapshot []byte}')
s=s.replace('f,e:=os.Open(p.path);mustOK(t,e);files=append(files,pack{f,p})',
'''f,e:=os.Open(p.path);mustOK(t,e)
    if p.size>remotePartBytes{f.Close();t.Fatal("unexpected large pack in bounded snapshot fixture",p.size)}
    data,e:=io.ReadAll(io.NewSectionReader(f,0,p.size));mustOK(t,e)
    if int64(len(data))!=p.size{t.Fatal("snapshot length differs")}
    files=append(files,pack{f,p,data})''')
s=s.replace('   var expected [][]byte','   captured:=int64(0);for _,p:=range files{captured+=int64(len(p.snapshot))}\n   var expected [][]byte')
s=s.replace('    var out [][]byte','    var out [][]byte;logical,native:=int64(0),int64(0)')
s=s.replace('build:=buildRemoteReadIndex;if mode==0{build=ma1274StockBuildRemoteReadIndex}\n     raw,e:=build(p.f,p.info.size,p.info.id,align);mustOK(t,e)',
'''var read io.ReaderAt=p.f
     if mode==1{read=bytes.NewReader(p.snapshot)}
     counter:=&ma1274At{ReaderAt:read}
     raw,e:=buildRemoteReadIndex(counter,p.info.size,p.info.id,align);mustOK(t,e)
     logical+=counter.n; if mode==0{native+=counter.n}''')
s=s.replace('sha=%x",lane,pair,mode,len(files),rd,tab,dict,indexBytes,cpu,wall,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs,hash.Sum(nil))',
'''sha=%x captured=%d logical=%d native=%d",lane,pair,mode,len(files),rd,tab,dict,indexBytes,cpu,wall,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs,hash.Sum(nil),captured,logical,native)''')
assert 'ma1274StockBuildRemoteReadIndex' not in s and 'logical=%d' in s
(p/'src/ma1274_test.go').write_text(s)
