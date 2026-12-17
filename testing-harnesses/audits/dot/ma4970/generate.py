from pathlib import Path
import sys
p,q=map(Path,sys.argv[1:]); s=p.read_text()
a=s.index("func (s *Store) remoteOffload(")
b=s.index("\n}\n",a)+3
m=s[a:b]
old="func (s *Store) remoteOffload(opt RemoteOffloadOptions) (RemoteOffloadReport, error) {"
new="""type ma4970Work struct { roots,lookups int }
func (s *Store) ma4970Offload(opt RemoteOffloadOptions, mode int, work *ma4970Work, observe func(string,[][]offloadMember)) (RemoteOffloadReport, error) {"""
assert m.count(old)==1
m=m.replace(old,new)
a1='''\towners := map[int32]map[string]struct{}{}
\trr, err := s.computeReachabilityObserved(false, func(scope rootScope, bucket, key string, chunks []chunkRef) {
\t\troot :='''
a2='''\towners := map[int32]map[string]struct{}{}
\tskip := mode != 0 && (opt.ignoreCohorts || opt.online && remoteBundleHold > 0)
\tvar obs rootObserver = func(scope rootScope, bucket, key string, chunks []chunkRef) {
        work.roots++
        if skip { return }
\t\troot :='''
assert m.count(a1)==1
m=m.replace(a1,a2)
old='\t\tfor _, c := range chunks {\n\t\t\tsum, err := decodeHexSHA256(c.SHA256)'
assert m.count(old)==1
m=m.replace(old,'\t\tfor _, c := range chunks {\n\t\t\twork.lookups++\n\t\t\tsum, err := decodeHexSHA256(c.SHA256)')
old='\t})\n\tif err != nil {'
assert m.count(old)==1
m=m.replace(old,'\t}\n\tif mode == 2 && skip { obs = nil }\n\trr, err := s.computeReachabilityObserved(false, obs)\n\tif err != nil {')
old="cohort: remoteCohort(owners[int32(i)], opt.ignoreCohorts)"
assert m.count(old)==1
m=m.replace(old,"cohort: remoteCohort(owners[int32(i)], opt.ignoreCohorts || skip)")
old='\tif !opt.Apply || len(groups) == 0 {'
assert m.count(old)==1
m=m.replace(old,'\tobserve("final",groups)\n'+old)
old="\tgroups := planRemoteObjects(cands, opt)"
assert m.count(old)==1
m=m.replace(old,old+'\n\tobserve("before-hold",groups)')
old="\tvar planned int64"
assert m.count(old)==1
m=m.replace(old,'\tobserve("before-cap",groups)\n'+old)
q.write_text(s[:b]+'\n\n'+m+s[b:])
