from pathlib import Path
s=Path('ma3548/ma3548_test.go').read_text()
s=s.replace('MA3548','MA3550').replace('ma3548Members','ma3550Members').replace('TestMA3550NativeAgeStorageTradeoff','TestMA3550AgeSelectedMaintenance')
s=s.replace('\n\t"math/rand/v2"','').replace('\n\t"syscall"','\n\t"syscall"\n"time"')
s=s.replace('useLooseLayout(t, "actual loose physical block measurement")','useLooseLayout(t, "actual loose physical block measurement")\n defer ma3550Age.Store(false)')
s=s.replace('var eligible, keep []row','var eligible, keep []row\n now:=time.Now().UTC().Truncate(24*time.Hour)')
s=s.replace('s.CreateMultipartUpload(target, key, "application/octet-stream", nil)','s.createMultipartUpload(target,key,"application/octet-stream",nil,now.AddDate(0,0,-20+ver))')
prefix='\t'*6
i=s.index(prefix+'rand.New(');j=s.index('\n'+prefix+'mustOK(t, s.Close())',i)
v='''					ma3550Age.Store(mode==1)
					ma3550LockedNS.Store(0)
					ma3550Sorted.Store(0)
					opt:=b4Opts()
					opt.Repack=false
					opt.MultipartExpiry=&multipartExpiryRule{Bucket:"active",Prefix:"history/",Days:2}
					nowPass:=time.Now()
					rep,e:=s.maintainOnline(t.Context(),opt)
					elapsed:=time.Since(nowPass).Nanoseconds()
					mustOK(t,e)
					if !rep.LiveSetOK||rep.ExpiredUploads!=128{t.Fatalf("real expiry did not publish exactly 128: %+v",rep)}
					var predicted,logical int64
					chosenOldest,n:=0,0
					s.mu.Lock()
					for _,x:=range eligible{
						if _,exists:=s.uploads[x.id];!exists{
							n++
							logical+=int64(len(x.data))
							if x.release==0{chosenOldest++}
							for _,id:=range x.sums{refs[id]--}
						}
					}
					s.mu.Unlock()
					if n!=128||mode==1&&(chosenOldest!=72||ma3550Sorted.Load()!=1){t.Fatalf("bad selected roster: %d oldest=%d",n,chosenOldest)}
					for id,k:=range refs{if k==0{predicted+=blocks[id]}}
'''
s=s[:i]+v+s[j:]
s=s.replace('oldest=%d logical=%d allocatedFreed=%d", cmake, r, mode, len(eligible), len(keep), chosenOldest, logical, actual)','oldest=%d logical=%d allocatedFreed=%d elapsed=%d lockNS=%d", cmake, r, mode, len(eligible), len(keep), chosenOldest, logical, actual,elapsed,ma3550LockedNS.Load())')
s=s.replace('actual part lifecycle, full-CAS last references and physically reclaimed loose blocks','actual triggered expiry, expiry guard and full-CAS last-reference checks')
s=s.replace('t.Log("MA3550 exact: actual triggered expiry, expiry guard and full-CAS last-reference checks")','''probe:=&Store{uploads:map[string]*multipartUpload{}}
 for i:=0;i<4100;i++{
      id:=fmt.Sprint(i)
      probe.uploads[id]=&multipartUpload{uploadID:id,bucket:"active",key:"history/q",createdAt:time.Unix(1735689600,0)}
 }
 ma3550Age.Store(true);ma3550Sorted.Store(0)
 if all:=probe.eligibleMultipartExpiry(&multipartExpiryRule{Bucket:"active",Prefix:"history/",Days:2},time.Unix(1760000000,0),128);len(all)!=128||ma3550Sorted.Load()!=0{t.Fatal("wide guard must not rank a large roster")}
 t.Log("MA3550 exact: actual triggered expiry, expiry guard and full-CAS last-reference checks")''')
assert 'elapsed=%d lockNS=%d' in s and 'rand.New' not in s and 'ma3550Sorted.Load()!=0' in s
Path('ma3550/ma3550_test.go').write_text(s)
