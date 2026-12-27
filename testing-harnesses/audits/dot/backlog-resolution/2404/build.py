from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
i=s.index('func (p *RecoveryPlan) recoveryArchives(');j=s.index('\n}\n',i)+2
f=s[i:j]
a='''		for _, ar := range st.Roots {
			for i := range p.Roots {
				r := &p.Roots[i]
				if r.held(ar) {'''
b='''		for _, ar := range st.Roots {
            var commitment string
            if ar.Kind == "volume" || ar.Kind == "tree" {
                k := volumeKind
                if ar.Kind == "tree" {
                    k = fileTreeKind
                }
                root := v.bundles.root(k, ar.ID, ar.Generation)
                if root == nil {
                    return recErr("archive %s: verified root %s@%d is absent", st.ID, ar.ID, ar.Generation)
                }
                commitment = hex.EncodeToString(root.commit[:])
            }
			for i := range p.Roots {
				r := &p.Roots[i]
				if r.held(ar) && (commitment == "" || r.Commitment == commitment) {'''
assert f.count(a)==1
Path(sys.argv[2]).write_text(s[:i]+f.replace(a,b,1)+s[j:])
Path(sys.argv[3]).write_text('package main\nimport "path/filepath"\n'+f.replace('recoveryArchives(', 'stockRecoveryArchives2404(',1)+'\n')
