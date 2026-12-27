from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text();i=s.index('func (p *RecoveryPlan) recoveryDomains(');j=s.index('\n}\n',i)+2;f=s[i:j]
a='''	p.Sources = append(p.Sources, src)
	name := "domains:" + set[:min(16, len(set))]
	for i := range p.Roots {
		// What the generation holds is the store as of its cut; a root it predates is not in it, and which roots those are is
		// known only once it is restored. A generation that is not behind holds them all.
		if src.Behind == 0 {
			p.Roots[i].Covered = append(p.Roots[i].Covered, name)
		}
	}
	return nil'''
b='''    var typed *mendSource
    if slices.ContainsFunc(p.Roots,func(r RecoveryRoot)bool{return r.Kind=="volume"||r.Kind=="tree"}) {
        sets,err:=scanProtSets(mp)
        if err!=nil{return err}
        typed=&mendSource{g:g,r:newProtPieceReader(g,sets,mp)}
        defer typed.r.close()
        typed.ents,err=typed.r.table()
        if err!=nil{return fmt.Errorf("recovery: domain metadata: %w",err)}
    }
	name := "domains:" + set[:min(16, len(set))]
    src.Roots=0
	for i := range p.Roots {
        r:=&p.Roots[i]
        covered:=src.Behind==0
        // Ordinary volume/tree publications do not advance the namespace
        // sequence. Only the exact captured root record establishes membership.
        if r.Kind=="volume" || r.Kind=="tree" {
            covered=false
            if !validSnapshotUUID(r.ID)||r.Generation==0{return recErr("invalid typed root %s",r.name())}
            k:=volumeKind
            if r.Kind=="tree"{k=fileTreeKind}
            path:=filepath.ToSlash(filepath.Join(k.dir,r.ID,fmt.Sprintf("%016x",r.Generation)+k.ext))
            if en:=typed.at(path);en!=nil {
                if en.size<1||en.size>volRootMaxSize {return recErr("domain root %s has invalid size",r.name())}
                raw,err:=typed.bytes(en)
                if err!=nil{return fmt.Errorf("recovery: domain root %s: %w",r.name(),err)}
                x,err:=parseBundleRoot(k,raw)
                if err!=nil{return err}
                if x.id!=r.ID||x.gen!=r.Generation{return recErr("domain root %s names another generation",r.name())}
                covered=hex.EncodeToString(x.commit[:])==r.Commitment
            }
        }
		if covered {
			r.Covered = append(r.Covered, name)
            src.Roots++
		}
	}
    p.Sources = append(p.Sources, src)
	return nil'''
assert f.count(a)==1
out=s[:i]+f.replace(a,b,1)+s[j:]
start=out.index("type RecoverySource struct {")
end=out.index("\n}",start)+2
part=out[start:end]
part=part.replace('Roots    int       `json:"roots"`','Roots    int       `json:"roots"` // archive catalog count; domain source coverage of requested roots')
out=out[:start]+part+out[end:]
Path(sys.argv[2]).write_text(out)
Path(sys.argv[3]).write_text('package main\n'+f.replace('recoveryDomains(', 'stockRecoveryDomains2420(',1)+'\n')
