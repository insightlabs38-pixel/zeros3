package main

import (
    "archive/tar"
    "bufio"
    "compress/gzip"
    "crypto/sha256"
    "fmt"
    "io"
    "os"
    "path/filepath"
    "sort"
    "testing"
)

func ma3073Names(t *testing.T,name string)[]string{
    t.Helper()
    f,err:=os.Open(name);if err!=nil{t.Fatal(err)};defer f.Close()
    z,err:=gzip.NewReader(f);if err!=nil{t.Fatal(err)};defer z.Close()
    reader:=tar.NewReader(z)
    seen:=map[string]bool{}
    for {
        h,err:=reader.Next()
        if err==io.EOF{break};if err!=nil{t.Fatal(err)}
        if h.Typeflag==tar.TypeReg{seen[h.Name]=true}
    }
    keys:=make([]string,0,len(seen))
    for k:=range seen{keys=append(keys,k)}
    sort.Strings(keys)
    return keys
}

func TestMA3073CapturedPages(t *testing.T){
    dir:=os.Getenv("MA3073_ARCHIVES")
    if dir==""{t.Fatal("archive root mandatory")}
    total:=0
    for _,archive:=range []string{"cmake-4.3.6.tar.gz","curl-8.24.0.tar.gz"}{
        keys:=ma3073Names(t,filepath.Join(dir,archive))
        f,err:=os.CreateTemp(t.TempDir(),"pages-");if err!=nil{t.Fatal(err)}
        t.Cleanup(func(){f.Close()})
        out:=&nsFileOut{bw:bufio.NewWriterSize(f,128*1024),h:sha256.New()}
        w:=&nsTableWriter{out:out}
        var payload [88]byte
        for copyID:=0;out.n<10<<20;copyID++{
            p:=fmt.Sprintf("%06d\x00",copyID)
            for _,k:=range keys{
                sum:=sha256.Sum256([]byte(k))
                copy(payload[:],sum[:])
                if err:=w.add([]byte(p+k),payload[:]);err!=nil{t.Fatal(err)}
            }
        }
        if err:=w.flush();err!=nil{t.Fatal(err)}
        if err:=out.bw.Flush();err!=nil{t.Fatal(err)}
        if err:=f.Sync();err!=nil{t.Fatal(err)}
        g:=&nsGen{f:f,id:6871}
        table:=&nsTable{g:g,dir:w.dir}
        hashes:=make([][32]byte,table.pages())
        for j:=range hashes{
            raw:=make([]byte,w.dir.Len[j])
            if _,err:=f.ReadAt(raw,int64(w.dir.Off[j]));err!=nil{t.Fatal(err)}
            hashes[j]=sha256.Sum256(raw)
        }
        for _,mib:=range []int{1,4}{
            budget:=mib<<20
            for _,shape:=range []string{"fit","repeated-over","rotated-over"}{
                for _,mode:=range []string{"stock","head","guarded"}{
                    g.cache=&nsPageCache{limit:int64(budget/16)}
                    var foreground,scan,bytesRead int
                    access:=func(i int,admit bool,fg bool){
                        before:=g.reads.Load()
                        var raw []byte
                        var err error
                        if admit {raw,err=table.page(i)} else {
                            k:=nsPageKey{g.id,uint32(i),false}
                            raw=g.cache.get(k)
                            if raw==nil {
                                raw,err=table.readPage(i,nil)
                                if err==nil{g.reads.Add(1)}
                            }
                        }
                        if err!=nil || sha256.Sum256(raw)!=hashes[i] {t.Fatalf("%s page %d changed: %v",mode,i,err)}
                        if g.reads.Load()!=before{
                            if fg{foreground++}else{scan++}
                            bytesRead+=len(raw)
                        }
                        total++
                    }
                    hot:=max(16,budget/(8*nsPageTarget))
                    for wave:=0;wave<6;wave++{
                        for j:=0;j<100;j++{access(j*29%hot,true,true)}
                        start:=hot+8
                        if shape=="rotated-over" {start+=((wave*157)%(table.pages()/3))}
                        lim:=budget*6/5
                        if shape=="fit" {lim=budget*2/3}
                        end,span:=start,0
                        for end<table.pages() && span<lim{
                            span+=int(w.dir.Len[end]);end++
                        }
                        if span<lim {t.Fatalf("fixture insufficient: %s span %d < %d",shape,span,lim)}
                        for j:=start;j<end;j++{
                            admit:=mode=="stock" || j-start<8 || (mode=="guarded"&&span<=budget)
                            access(j,admit,false)
                            if (j-start)%17==0{access((j-start)*31%hot,true,true)}
                        }
                        for j:=0;j<100;j++{access(j*29%hot,true,true)}
                    }
                    t.Logf("MA3073_PAIR archive=%s cap=%d shape=%s mode=%s point-miss=%d scan-miss=%d logical-bytes=%d",
                         archive,mib,shape,mode,foreground,scan,bytesRead)
                }
            }
        }
    }
    t.Logf("MA3073 exact returned pages=%d",total)
}
