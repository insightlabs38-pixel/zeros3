from pathlib import Path
p=Path(__file__).resolve().parent;q=p.parent
s=(q/'recovery-df7172/src/zeros3.go').read_text()
anchor='func (s *Store) maintainPass(ctx context.Context, opt MaintOptions)'
assert s.count(anchor)==1
s=s.replace(anchor,'var ma1432DeadOnly atomic.Bool\n\n'+anchor)
a='''		carry, err = s.carryLivePacks(doomed, live, dest, opt.TargetBytes, enc, &rres)
		rep.PacksWritten += rres.PacksWritten'''
assert s.count(a)==1
s=s.replace(a,'''		carry, err = s.carryLivePacks(doomed, live, dest, opt.TargetBytes, enc, &rres)
        if ma1432DeadOnly.Load() && errors.Is(err,errMaintStageBudget) &&
           rres.PacksWritten==0 && rres.HeldPacks==0 && dest==nil && opt.Layout!=layoutRecon && opt.GC {
            var dead []packUsage
            for _,u:=range doomed{if u.fullyDead(){dead=append(dead,u)}}
            if len(dead)>0&&len(dead)<len(doomed){
                for _,u:=range doomed{
                    if !u.fullyDead(){
                        s.retire.cancel(u.tier,u.ID)
                        rep.PacksDeferred++
                        rep.DeferredSourceBytes+=u.Size
                        rep.RewriteSourceBytes-=min(rep.RewriteSourceBytes,u.Size)
                    }
                }
                doomed=dead
                rres=RepackResult{}
                // Retry only the independent dead selection. Continue all
                // usual pin, carry, validation and retirement gates.
                carry,err=s.carryLivePacks(doomed,live,dest,opt.TargetBytes,enc,&rres)
            }
        }
		rep.PacksWritten += rres.PacksWritten''')
(p/'src/zeros3.go').write_text(s)
t=(q/'ma1431/src/ma1431_stage_progress_test.go').read_text().replace('MA1431','MA1432')
t=t.replace('"fmt"','"fmt"\n "os"\n "syscall"')
t=t.replace('var physical int64','var physical,gcNet int64')
t=t.replace('[]string{"roomy", "floor", "cap-fit", "cap-fail"}','[]string{"roomy", "floor", "cap-fit", "cap-fail","cap-dead-only","cap-revive"}')
a='t.Run(lane, func(t *testing.T) {'
assert t.count(a)==1
t=t.replace(a,'''if lane=="cap-revive"&&size!=8192{continue}
    '''+a+'''
                ma1432DeadOnly.Store(lane=="cap-dead-only"||lane=="cap-revive")
                defer ma1432DeadOnly.Store(false)
                revived:=false
                observed:=map[string][]byte{}
                for k,v:=range want{observed[k]=v}
''',1)
a='case "cap-fail":\n\t\t\t\t\t\tallowed = 16 << 10'
assert t.count(a)==1
t=t.replace(a,'case "cap-fail", "cap-dead-only", "cap-revive":\n\t\t\t\t\t\tallowed = 16 << 10',1)
a='r, e := s.maintainOnline(context.Background(), opt)'
assert t.count(a)==1
t=t.replace(a,'''blocks:=func()int64{
                   var total int64
                   for _,path:=range packFiles(t,dir){
                      fi,e:=os.Stat(path);mustOK(t,e)
                      native,ok:=fi.Sys().(*syscall.Stat_t);if !ok{t.Fatal("missing allocated-byte accounting")}
                      total+=native.Blocks*512
                   }
                   return total
                }
                before:=blocks()
                if lane=="cap-revive"{
                    previous:=testHook
                    defer func(){testHook=previous}()
                    testHook=func(point string){
                        if point!=hookMaintCarried||revived{return}
                        revived=true
                        body:=df72Text(2000,size)
                        _,e:=s.PutObject("b","revived",body,"application/octet-stream",nil);mustOK(t,e)
                        observed["revived"]=body
                    }
                }
                '''+a)
a='''				case "cap-fail":
					if r.Deferred == "" || r.PacksWritten != 0 || r.PacksRetired != 0 {
						t.Fatalf("dead retirement not blocked as expected: %+v", r)
					}'''
a='\n'.join('\t'+line for line in a.splitlines())
assert t.count(a)==1
t=t.replace(a,a+'''
                case "cap-dead-only":
                    if r.Deferred!=""||r.PacksWritten!=0||r.PacksRetired!=1||r.PacksDeferred==0||r.NetBytesReclaimed!=gcNet{
                       t.Fatalf("tiny-cap selective progress did not match stock GC-only: %+v, gcNet=%d",r,gcNet)
                    }
                case "cap-revive":
                    if !revived||r.BytesWritten>allowed {t.Fatalf("revival control missed or exceeded cap: %+v",r)}
''')
a='''t.Logf("MA1432 size=%d lane=%s allowance=%d written=%d retired=%d bytes_written=%d reclaimed=%d stage_deferred=%t floor_deferred=%d",'''
assert t.count(a)==1
t=t.replace(a,'''				t.Logf("MA1432 size=%d lane=%s allowance=%d written=%d retired=%d bytes_written=%d reclaimed=%d stage_deferred=%t floor_deferred=%d blocks_freed=%d",''')
t=t.replace('r.Deferred != "", r.SpaceDeferred)','r.Deferred != "", r.SpaceDeferred,before-blocks())')
a='t.Logf("MA1432 fallback size=%d reclaim=%d", size, gc.NetBytesReclaimed)'
assert t.count(a)==1
t=t.replace(a,'gcNet=gc.NetBytesReclaimed\n '+a)
t=t.replace('mustOK(t, s.Close())','''if lane=="cap-dead-only"{
                    retry,e:=s.maintainOnline(context.Background(),opt);mustOK(t,e)
                    if retry.Deferred==""||retry.PacksWritten!=0||retry.PacksRetired!=0{t.Fatalf("raw-only tight-cap retry must still defer: %+v",retry)}
                 }
                 mustOK(t,s.Close())''')
t=t.replace('for k, d := range want {','for k, d := range observed {')
(p/'src/ma1432_tight_stage_linux_test.go').write_text(t)
