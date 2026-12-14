from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text().split('func TestMA3188Reproof')[0]
s=s.replace('\n\t"net/http"','')
s=s.replace('arm > 1','arm > 3').replace('ma3188Enabled.Store(arm == 1)','ma3190Mode.Store(uint32(arm))').replace('defer ma3188Enabled.Store(false)','defer ma3190Mode.Store(0)')
s=s.replace('if n != 29126 {\n\t\tt.Fatal("CMake namespace changed", n)','if n < 512 {\n\t\tt.Fatal("archive namespace too small", n)')
s=s.replace('[]int{0, 3919, 7838, 15757, 21676, n - 1, n}','[]int{0, n/7, n/4, n/2, 3*n/4, n - 1, n}')
s=s.replace('\tma3188Reused.Store(0)\n\tma3188PageChecks.Store(0)\n','')
l=s.index('\tif ma3188Reused.Load()');q=s.index('\tsrv.snapSessions.mu.Lock()',l);s=s[:l]+s[q:]
s=s.replace('var tokens []string','var tokens []string\n\topenStart := time.Now()\n\topenCPU0 := fb13CPU()')
s=s.replace('\theld := ma3175Heap()', '\topenElapsed := time.Since(openStart)\n\topenCPU := fb13CPU()-openCPU0\n\theld := ma3175Heap()')
s=s.replace('if charge < 4*1000000','if charge < 4*1000')
s=s.replace('MA3188_RESULT arm=%d exact=%d proof=%x reused=%d rehashed_pages=%d','MA3190_RESULT corpus=%s rows=%d arm=%d exact=%d proof=%x').replace('open_alloc=%d signed_alloc=', 'open_alloc=%d open_ns=%d open_cpu_ns=%d signed_alloc=').replace('arm, count, proof.Sum(nil), ma3188Reused.Load(), ma3188PageChecks.Load()', 'os.Getenv("MA3190_ARCHIVE"), n, arm, count, proof.Sum(nil)').replace('held.TotalAlloc-before.TotalAlloc, mem1.TotalAlloc','held.TotalAlloc-before.TotalAlloc, openElapsed.Nanoseconds(), openCPU.Nanoseconds(), mem1.TotalAlloc')
s=s.replace('filepath.Join(os.Getenv("MA3188_ROOT"), "lr735", "fixture", "cmake-4.3.6.tar.gz")','filepath.Join(os.Getenv("MA3188_ROOT"), os.Getenv("MA3190_ARCHIVE"))')
s=s.replace('TestMA3188SharedIndexHeap','TestMA3190MetadataPageDecode')
b.write_text(s)
