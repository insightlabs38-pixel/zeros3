from pathlib import Path
s=Path('ma3550/ma3550_test.go').read_text().replace('"os"','"os"\n"sync/atomic"').replace('MA3550','MA3554').replace('TestMA3554AgeSelectedMaintenance','TestMA3554PhysicalExpiryComposition')
s=s.replace('defer ma3550Age.Store(false)','defer ma3550Age.Store(false)\n defer ma3528ExpiryWidth.Store(0)')
s=s.replace('rounds := 3','rounds := 5')
s=s.replace('rounds = 1','rounds = 1')
a='for r := 0; r < rounds; r++ {\n\t\t\t\tfor _, mode := range []int{r % 2, 1 - r%2} {'
b='''var freedByAge [5][2]int64
			for r := 0; r < rounds; r++ {
				for _, xmode := range []int{0,1,4,2,3} {
                    mode := (r + xmode) % 5'''
assert s.count(a)==1
s=s.replace(a,b)
s=s.replace('now.AddDate(0, 0, -20+ver)','now.AddDate(0, 0, -20+ver).Add(time.Duration(rep*1000+i)*time.Nanosecond)')
s=s.replace('ma3550Age.Store(mode == 1)','''age := mode==1||mode==3
					ma3550Age.Store(age)
					width := int32(1)
					if mode==2||mode==3 {width=16}
					ma3528ExpiryWidth.Store(width)''')
x='rep, e := s.maintainOnline(t.Context(), opt)'
assert s.count(x)==1
s=s.replace(x,'''originalFault:=testJournalFault
					defer func(){testJournalFault=originalFault}()
					var syncs atomic.Int64
					testJournalFault=func(point string,_ int)(int,error){
						if point==faultJournalSync{syncs.Add(1)}
						return 0,nil
					}
					rep, e := s.maintainOnline(t.Context(), opt)
					testJournalFault=originalFault''')
s=s.replace('mode == 1 && (chosenOldest','age && (chosenOldest')
s=s.replace('elapsed=%d lockNS=%d", cmake, r, mode, len(eligible), len(keep), chosenOldest, logical, actual, elapsed, ma3550LockedNS.Load())','elapsed=%d lockNS=%d syncs=%d", cmake, r, mode, len(eligible), len(keep), chosenOldest, logical, actual, elapsed, ma3550LockedNS.Load(),syncs.Load())\n if age {freedByAge[r][mode/2]=actual}')
marker='\n\t\t})\n\t}\n\tprobe :='
assert s.count(marker)==1
s=s.replace(marker,''' 
            for r:=0;r<rounds;r++{
                if freedByAge[r][0]!=freedByAge[r][1]{
                    t.Fatalf("grouped append changed age cohort's actual physical result: %v",freedByAge[r])
                }
            }
        })
    }
    probe :=''')
s=s.replace('actual triggered expiry, expiry guard and full-CAS last-reference checks','identical physical reclaim under both age arms and all expiry/last-reference checks')
assert 'syncs=%d' in s and 'freedByAge[r][mode/2]' in s
Path('ma3554/ma3554_test.go').write_text(s)
