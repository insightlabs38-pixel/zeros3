from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text().replace('TestMA4434PhysicalInvalidation','TestMA4438ResidentTargetFlags').replace('MA4434','MA4438').replace('"maps"', '"maps"\n"runtime"\n"time"')
s=s.replace('if !touched[int32(j)] && fresh != base[int32(j)] {','''old,_,err:=s.ma4438ClassifyStock(b,int32(j),&tierTargets{want:policy},nil,nil)
            ok4434(t,err)
            if fresh!=old{t.Fatal("resident flags changed class",label,j,fresh,old)}
            if !touched[int32(j)] && fresh != base[int32(j)] {''')
at=s.rfind('\n}')
s=s[:at]+'''
	if a.packs[0].tier != tierHot {t.Fatal("unexpected fixture order")}
	single:=sha256.Sum256(bytes.Repeat([]byte("unique wider 0 record/"),200))
	missing:=sha256.Sum256([]byte("ma4438 missing digest"))
	exact:=func(st *packState,d [32]byte,idx int32,tr tier)(bool,bool){
		var buf [4]packLoc
		seen,first,other:=false,false,false
		for _,r:=range st.appendLocs(buf[:0],d){
			if r.tier!=tr{continue}
			if !seen{seen=true;first=r.pack==idx}
			other=other||r.pack!=idx
		}
		return first,other
	}
	for _,state:=range []*packState{a,a.withoutPacks(warm[:1]),a.withoutPacks(warm)}{
		for _,d:=range append(append([][32]byte(nil),ds...),single,missing){
			for j:=range state.packs{for tr:=tierHot;tr<=tierCold;tr++{
				x,y:=exact(state,d,int32(j),tr);g,h:=state.placementFlagsRAM(d,int32(j),tr)
				if x!=g||y!=h{t.Fatal("exact flag disagreement",j,tr,x,y,g,h)}
			}}
		}
	}
	for _,k:=range []struct{label string;digest [32]byte;tr tier}{
		{"duplicates",ds[0],tierWarm},{"singleton",single,tierHot},{"missing",missing,tierHot},
	}{for round:=range 6{for j:=range 2{
		stock:=(round+j)%2==0
		var m,n runtime.MemStats;runtime.ReadMemStats(&m);start:=time.Now()
		x,y:=false,false
		for q:=range 8192{
			if stock{x,y=exact(a,k.digest,int32(q%24),k.tr)}else{x,y=a.placementFlagsRAM(k.digest,int32(q%24),k.tr)}
		}
		ns:=time.Since(start).Nanoseconds();runtime.ReadMemStats(&n)
		u,v:=exact(a,k.digest,8191%24,k.tr)
		if x!=u||y!=v{t.Fatal("timing arm changed choice",k.label)}
		t.Logf("MA4438 shape=%s stock=%t round=%d alloc=%d wall_ns=%d",k.label,stock,round,n.TotalAlloc-m.TotalAlloc,ns)
	}}}
'''+s[at:]
p.write_text(s)
