package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestMA4564BackupScratch(t *testing.T) {
	must := func(e error) { t.Helper(); if e != nil { t.Fatal(e) } }
	work := t.TempDir()
	src := filepath.Join(work,"source")
	must(os.MkdirAll(src,0700))
	fixture := filepath.Join(runtime.GOROOT(),"src","crypto")
	used:=0
	wantFiles:=map[string][32]byte{}
	must(filepath.WalkDir(fixture,func(path string,e fs.DirEntry,err error) error{
		if err!=nil{return err}
		if e.IsDir()||filepath.Ext(path)!=".go"||used>=384{return nil}
		x,err:=os.ReadFile(path);if err!=nil{return err}
		if len(x)>256<<10{return nil}
		rel,err:=filepath.Rel(fixture,path);if err!=nil{return err}
		p:=filepath.Join(src,rel)
		if err=os.MkdirAll(filepath.Dir(p),0700);err!=nil{return err}
		if err=os.WriteFile(p,x,0600);err!=nil{return err}
		wantFiles[rel]=sha256.Sum256(x);used++
		return nil
	}))
	if used!=384{t.Fatal("incomplete source fixture",used)}
	for i:=0;i<4;i++ {
		rel:=fmt.Sprintf("sparse-%d",i)
		p:=filepath.Join(src,rel)
		f,e:=os.OpenFile(p,os.O_WRONLY|os.O_CREATE|os.O_EXCL,0600);must(e)
		must(f.Truncate(4<<20))
		if i>0{_,e=f.WriteAt([]byte{1,43,byte(i),255},int64(i)*(1<<20)+7);must(e)}
		must(f.Close())
		x,e:=os.ReadFile(p);must(e);wantFiles[rel]=sha256.Sum256(x)
	}
	must(os.WriteFile(filepath.Join(src,"empty"),nil,0600))
	wantFiles["empty"]=sha256.Sum256(nil)
	measure:=func(label string,fn func()){
		runtime.GC()
		var a,b runtime.MemStats
		runtime.ReadMemStats(&a)
		now:=time.Now()
		fn()
		elapsed:=time.Since(now)
		runtime.ReadMemStats(&b)
		t.Logf("MA4564 stage=%s files=%d total_alloc=%d mallocs=%d elapsed_ms=%d",label,len(wantFiles),b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs,elapsed.Milliseconds())
	}
	capture:=func(art string,base *backupBase)([]byte,captureStats){
		must(os.MkdirAll(art,0700))
		var inv bytes.Buffer
		inv.WriteString(backupInventoryHeader)
		stats,e:=captureStore(src,filepath.Join(art,backupImageDir),&inv,nil,base);must(e)
		must(os.WriteFile(filepath.Join(art,backupInventoryName),inv.Bytes(),0600))
		if stats.Files!=int64(len(wantFiles)){t.Fatal("capture layout",stats)}
		return inv.Bytes(),stats
	}
	a,b:=filepath.Join(work,"a"),filepath.Join(work,"b")
	var inv1,inv2 []byte
	measure("capture",func(){inv1,_=capture(a,nil)})
	var inventory []backupInventoryLine
	_,_,e:=readBackupInventory(filepath.Join(a,backupInventoryName),func(l backupInventoryLine)error{inventory=append(inventory,l);return nil});must(e)
	i:=1
	base:=&backupBase{image:filepath.Join(a,backupImageDir),ok:true,cur:inventory[0],next:func()(backupInventoryLine,bool){
		if i>=len(inventory){return backupInventoryLine{},false};v:=inventory[i];i++;return v,true
	}}
	measure("linked",func(){var stats captureStats;inv2,stats=capture(b,base);if stats.Linked!=int64(len(wantFiles)){t.Fatal("linked capture",stats)}})
	if !bytes.Equal(inv1,inv2){t.Fatal("inventory bytes changed")}
	out:=filepath.Join(work,"restore")
	rec:=&backupRecord{Backup:"ma4564",InventorySHA256:fmt.Sprintf("%x",sha256.Sum256(inv2))}
	var rep RemoteRestoreReport
	measure("restore",func(){must(restoreCopy(b,out,rec,&rep))})
	if rep.Files!=int64(len(wantFiles)){t.Fatal("restore file count",rep.Files)}
	for name,sum:=range wantFiles{
		p0,p1,p2:=filepath.Join(a,backupImageDir,name),filepath.Join(b,backupImageDir,name),filepath.Join(out,name)
		for _,p:=range []string{p0,p1,p2}{
			data,e:=os.ReadFile(p);must(e)
			if sha256.Sum256(data)!=sum{t.Fatal("file digest drift",name,p)}
		}
		f0,e:=os.Stat(p0);must(e);f1,e:=os.Stat(p1);must(e);f2,e:=os.Stat(p2);must(e)
		if !os.SameFile(f0,f1)||os.SameFile(f1,f2){t.Fatal("independent restore/link contract",name)}
		if len(name)>7&&name[:7]=="sparse-"&&allocatedBytes(p2)!=allocatedBytes(filepath.Join(src,name)){
			t.Fatal("sparse allocation drift",name,allocatedBytes(p2),allocatedBytes(filepath.Join(src,name)))
		}
	}
}
