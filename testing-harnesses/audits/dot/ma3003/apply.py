from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a,b=s.index("func (s *Store) planBundleSnapshotFrame("),s.index("// writeBundleManifestRecords")
q=s[a:b]
i=q.index("{\n")
dispatch=q[:i+2]+"""	if ma3003UseCompact.Load() {return s.ma3003CompactBundlePlan(d,frame)}
	return s.ma3003StockBundlePlan(d,frame)
}

var ma3003UseCompact atomic.Bool
var ma3003Chosen atomic.Int64

"""
stock=q.replace("planBundleSnapshotFrame(","ma3003StockBundlePlan(",1)
alt=q.replace("planBundleSnapshotFrame(","ma3003CompactBundlePlan(",1)
m="\tfor _, r := range sp.refs {"
assert alt.count(m)==1
alt=alt.replace(m,"\tbuilder:=ma3003PlanRows{}\n"+m)
m="""		if sp.plan, err = appendManifestChunks(sp.plan, m); err != nil {
			return sp, err
		}
	}
	sp.occurrences = int64(len(sp.plan))"""
assert alt.count(m)==1
alt=alt.replace(m,"""		if err=builder.appendManifest(m);err!=nil {return sp,err}
	}
	sp.occurrences=int64(builder.occurrences)
	sp.plan=builder.rows""")
alt+='''
type ma3003PlanRows struct {
	rows []bundleChunkDesc
	index map[[32]byte]uint32
	occurrences int
	tried bool
}

func (p *ma3003PlanRows) add(d bundleChunkDesc) {
	if p.index!=nil {
		if n,ok:=p.index[d.sha];ok {
			if n==d.length {return}
		} else if len(p.index)>=65536 {
			p.index=nil
		} else {
			p.index[d.sha]=d.length
		}
	}
	p.rows=append(p.rows,d)
}
func (p *ma3003PlanRows) appendManifest(m manifestV1) error {
	if p.occurrences+len(m.Chunks)>maxBundleChunkOccurrences {
		return bundleErr("snapshot references more than %d chunk occurrences",maxBundleChunkOccurrences)
	}
	p.occurrences+=len(m.Chunks)
	for _,c:=range m.Chunks {
		sha,_:=decodeHexSHA256(c.SHA256)
		p.add(bundleChunkDesc{sha:sha,length:uint32(c.Length)})
		if !p.tried&&len(p.rows)>=8192 {
			p.tried=true
			var sample [512][32]byte
			for i:=range sample {sample[i]=p.rows[i*16].sha}
			slices.SortFunc(sample[:],func(a,b [32]byte)int{return bytes.Compare(a[:],b[:])})
			if len(slices.Compact(sample[:]))<=384 {
				ma3003Chosen.Add(1)
				p.index=make(map[[32]byte]uint32,2048)
				old:=p.rows
				p.rows=p.rows[:0]
				for _,d:=range old {p.add(d)}
			}
		}
	}
	return nil
}

'''
Path(sys.argv[2]).write_text(s[:a]+dispatch+stock+alt+s[b:])
