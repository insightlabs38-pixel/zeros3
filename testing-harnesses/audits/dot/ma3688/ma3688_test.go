package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func TestMA3688CachePressure(t *testing.T){
	useProductionLayout(t)
	defer func(){ma3688Reserve=false}()
	d:=t.TempDir()
	s,e:=OpenStore(d);mustOK(t,e)
	mustOK(t,s.CreateBucket("b"))
	keys,width,rounds:=512,128,5
	if os.Getenv("MA3688_RACE")=="1"{keys,width,rounds=192,32,1}
	for i:=0;i<keys;i++{
		key:=fmt.Sprintf("archives/%04d",i)
		for j:=0;j<=width;j++{
			_,e=s.PutObject("b",key,[]byte(fmt.Sprintf("small-real-version-%d",j)),"text/plain",nil)
			mustOK(t,e)
		}
	}
	s.ns.wg.Wait();mustOK(t,s.nsPublishNow(1));s.ns.wg.Wait();mustOK(t,s.Close())
	s,e=OpenStore(d);mustOK(t,e);defer s.Close()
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
