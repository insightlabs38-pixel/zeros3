from pathlib import Path
s=Path('ma3494/ma3494_test.go').read_text()
s=s.replace('MA3494','MA3508').replace('FixedSignedNamespaceMix','SignedNamespaceComposition').replace('"os"','"os"\n"runtime"')
s=s.replace('defer ma3484SortBuckets.Store(0)','defer ma3508XML.Store(false)\n defer ma3508Unlock.Store(false)')
s=s.replace('[]int{64, 4096}','[]int{64, 2048, 4096}').replace('rounds, heads, lists, puts := 4, 128, 16, 16','rounds, heads, lists, puts := 10, 128, 16, 16')
left=s.index('\t\t\tphases :=')
right=s.index('\n\t\t\t\t\ttype job struct',left)
s=s[:left]+'''			var phases [10][5]int
            base:=[5]int{0,1,4,2,3}
            for r:=0;r<5;r++ {
                for p,i:=range base{
                    phases[r][p]=(r+i)%5
                    phases[r+5][4-p]=(r+i)%5
                }
            }
            for r:=0;r<rounds;r++ { for _,m:=range phases[r] {
                ma3508Unlock.Store(m==1||m==3)
                ma3508XML.Store(m==2||m==3)'''+s[right:]
s=s.replace('now := time.Now()','runtime.GC()\n var a,bmem runtime.MemStats\n runtime.ReadMemStats(&a)\n now := time.Now()')
s=s.replace('ns := time.Since(now).Nanoseconds()','ns := time.Since(now).Nanoseconds()\n runtime.ReadMemStats(&bmem)')
s=s.replace('wallNS=%d lockNS=%d listP95=%d headP95=%d putP95=%d lists=%d heads=%d puts=%d", size, r, m, ns, ma3484BucketLockNS.Load(),','wallNS=%d bytes=%d allocs=%d listP95=%d headP95=%d putP95=%d lists=%d heads=%d puts=%d", size, r, m, ns, bmem.TotalAlloc-a.TotalAlloc,bmem.Mallocs-a.Mallocs,')
assert 'ma3484' not in s and 'bmem.TotalAlloc' in s and 'phases[r+5][4-p]' in s
Path('ma3508/ma3508_test.go').write_text(s)
