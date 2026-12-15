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
"strings"
"strconv"
"syscall"
)

func ma3688Shape()(label string,keys,width,rounds int){
	if os.Getenv("MA3704_RACE")=="1"{return "small",192,32,1}
	return "large",512,128,5
}

func TestMA3704Seed(t *testing.T){
	useProductionLayout(t)
	root:=os.Getenv("MA3704_ROOT")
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


func ma3704Physical(t *testing.T)int64{
	data,e:=os.ReadFile("/proc/self/io")
	if e!=nil{t.Skip("process storage counters unavailable")}
	for _,line:=range strings.Split(string(data),"\n"){
		if strings.HasPrefix(line,"read_bytes:"){
			n,e:=strconv.ParseInt(strings.TrimSpace(strings.TrimPrefix(line,"read_bytes:")),10,64)
			mustOK(t,e);return n
		}
	}
	t.Skip("process read_bytes unavailable");return 0
}

func TestMA3704CachePhysical(t *testing.T){
	useProductionLayout(t)
	defer func(){ma3688Reserve=false}()
	label,keys,width,rounds:=ma3688Shape()
	root:=os.Getenv("MA3704_ROOT")
	seed:=filepath.Join(root,"seed-"+label)
	digest,e:=os.ReadFile(filepath.Join(seed,"journal.sha256"));mustOK(t,e)
	d:=t.TempDir();copyTreeT(t,filepath.Join(seed,"archive"),d)
	before:=sha256.Sum256(journalBytes(t,d))
	if string(digest)!=fmt.Sprintf("%x\n",before){t.Fatal("seed digest drift")}
	s,e:=OpenStore(d);mustOK(t,e);defer s.Close()
	g:=s.ns.gen
	if g==nil{t.Fatal("no exact row generation")}
	// The clone created fresh dirty file pages. Flush these first
	// so the subsequent per-descriptor DONTNEED has a fair chance.
	mustOK(t,g.f.Sync())
	keep:=1
	opt:=historyPruneOptions{Bucket:"b",Prefix:"archives/",KeepLast:&keep}
	ma3688Reserve=false
	want,e:=s.PlanHistoryPrune(opt);mustOK(t,e)
	if want.HistoricalExamined!=keys*width||want.HistoricalSelected!=keys*(width-1){t.Fatal("seed does not have the planned scope")}
	for _,cache:=range []string{"0","16"}{
		for _,cold:=range []bool{false,true}{
			t.Run(fmt.Sprintf("cap-%s-cold-%t",cache,cold),func(t *testing.T){
				t.Setenv("ZEROS3_NS_PAGE_CACHE_MIB",cache)
				for r:=0;r<rounds;r++{
					arms:=[]int{0,1,2}
					if r%2!=0{arms=[]int{2,1,0}}
					for _,m:=range arms{
						g.cache=newNSPageCache()
						ma3688Reserve=m==1
						if cold{
							_,_,errno:=syscall.Syscall6(syscall.SYS_FADVISE64,g.f.Fd(),0,0,4,0,0)
							if errno!=0{t.Skipf("DONTNEED unsupported: %v",errno)}
						}
						runtime.GC()
						phys,page:=ma3704Physical(t),g.reads.Load()
						var a,z runtime.MemStats;runtime.ReadMemStats(&a)
						start:=time.Now()
						got,e:=s.PlanHistoryPrune(opt)
						ns:=time.Since(start).Nanoseconds()
						runtime.ReadMemStats(&z)
						after:=ma3704Physical(t)
						mustOK(t,e)
						if !reflect.DeepEqual(got,want){t.Fatal("cold witness changed plan")}
						t.Logf("MA3704 price cache=%s hint=%t r=%d arm=%d ns=%d alloc=%d pageReads=%d readBytes=%d",cache,cold,r,m,ns,z.TotalAlloc-a.TotalAlloc,g.reads.Load()-page,after-phys)
					}
				}
			})
		}
	}
	if before!=sha256.Sum256(journalBytes(t,d)){t.Fatal("journal changed during read-only pressure")}
	t.Log("MA3704 exact: whole plans match; cold classification comes from measured bytes only")
}
