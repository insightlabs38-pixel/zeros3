package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func ma3688Shape()(label string,keys,width,rounds int){
	if os.Getenv("MA3688_RACE")=="1"{return "small",192,32,1}
	return "large",512,128,5
}

func TestMA3688Seed(t *testing.T){
	useProductionLayout(t)
	root:=os.Getenv("MA3688_ROOT")
	if root==""{t.Fatal("exact seed workspace required")}
	label,keys,width,_:=ma3688Shape()
	seed:=filepath.Join(root,"seed-"+label)
	if _,e:=os.Stat(filepath.Join(seed,"journal.sha256"));e==nil{return}
	tmp,e:=os.MkdirTemp(root,"building-"+label+"-");mustOK(t,e)
	defer os.RemoveAll(tmp)
	d:=filepath.Join(tmp,"archive")
	s,e:=OpenStore(d);mustOK(t,e)
	mustOK(t,s.CreateBucket("b"))
	for i:=0;i<keys;i++{
		key:=fmt.Sprintf("archives/%04d",i)
		for j:=0;j<=width;j++{
			_,e=s.PutObject("b",key,[]byte(fmt.Sprintf("small-real-version-%d",j)),"text/plain",nil)
			mustOK(t,e)
		}
	}
	s.ns.wg.Wait();mustOK(t,s.nsPublishNow(1));s.ns.wg.Wait();mustOK(t,s.Close())
	sha:=fmt.Sprintf("%x",sha256.Sum256(journalBytes(t,d)))
	mustOK(t,os.WriteFile(filepath.Join(tmp,"journal.sha256"),[]byte(sha+"\n"),0600))
	mustOK(t,os.Rename(tmp,seed))
	t.Logf("MA3688 seed %s original journal %s",label,sha)
}

func TestMA3688CachePressure(t *testing.T){
	useProductionLayout(t)
	defer func(){ma3688Reserve=false}()
	label,keys,width,rounds:=ma3688Shape()
	seed:=filepath.Join(os.Getenv("MA3688_ROOT"),"seed-"+label)
	digest,e:=os.ReadFile(filepath.Join(seed,"journal.sha256"));mustOK(t,e)
	original:=filepath.Join(seed,"archive")
	if string(digest)!=fmt.Sprintf("%x\n",sha256.Sum256(journalBytes(t,original))){
		t.Fatal("wrong immutable seed journal")
	}
	d:=t.TempDir()
	copyTreeT(t,original,d)
	s,e:=OpenStore(d);mustOK(t,e);defer s.Close()
	if s.ns.gen==nil || s.ns.hist==nil{t.Fatal("no immutable archived pages")}
	gen:=s.ns.gen
	keep:=1
	opt:=historyPruneOptions{Bucket:"b",Prefix:"archives/",KeepLast:&keep}
	before:=sha256.Sum256(journalBytes(t,d))
	ma3688Reserve=false
	want,e:=s.PlanHistoryPrune(opt);mustOK(t,e)
	if want.HistoricalSelected!=keys*(width-1)||want.HistoricalExamined!=keys*width{t.Fatal("inexact history geometry")}
	size:=0
	for _,n:=range s.ns.hist.dir.Len{size+=int(n)}
	t.Logf("MA3688 fixture records=%d pages=%d bytes=%d",keys*width,len(s.ns.hist.dir.Len),size)
	for _,size:=range []string{"0","1","16"}{
		t.Run("cap-"+size,func(t *testing.T){
			t.Setenv("ZEROS3_NS_PAGE_CACHE_MIB",size)
			for r:=0;r<rounds;r++{
				arms:=[]int{0,1,2}
				if r%2==1{arms=[]int{2,1,0}}
				for _,m:=range arms{
					gen.cache=newNSPageCache()
					ma3688Reserve=m==1
					reads:=gen.reads.Load()
					runtime.GC()
					var a,b runtime.MemStats;runtime.ReadMemStats(&a)
					start:=time.Now()
					got,e:=s.PlanHistoryPrune(opt)
					ns:=time.Since(start).Nanoseconds();runtime.ReadMemStats(&b)
					mustOK(t,e)
					if !reflect.DeepEqual(got,want){t.Fatal("plan or accounting changed")}
					t.Logf("MA3688 price cap=%s r=%d arm=%d ns=%d alloc=%d pageReads=%d",size,r,m,ns,b.TotalAlloc-a.TotalAlloc,gen.reads.Load()-reads)
				}
			}
		})
	}
	if sha256.Sum256(journalBytes(t,d))!=before{t.Fatal("planning wrote journal")}
	t.Log("MA3688 exact: every cache pressure case returned the original ordered plan with zero journal changes")
}
