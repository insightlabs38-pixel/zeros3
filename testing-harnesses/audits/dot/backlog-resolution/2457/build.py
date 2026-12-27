from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('type OptimizePolicy struct {');b=s.index('\n}',a)
# A serialized distinct explicit policy preserves exact memo/cache keys.
s=s[:b]+'\n ExplicitNoGenericForms bool `json:"explicit_no_generic_forms,omitempty"` // both generic form disables were explicitly requested'+s[b:]
a=s.index('func (p OptimizePolicy) norm()');b=s.index('\n}\n',a)+2;f=s[a:b]
q='''\tif !p.AllowDelta && !p.AllowRep {
		p.AllowDelta = true
	}'''
assert f.count(q)==1
f=f.replace(q,'''    if p.ExplicitNoGenericForms {
        p.AllowDelta,p.AllowRep=false,false
    } else if !p.AllowDelta && !p.AllowRep {
        p.AllowDelta = true
    }''',1)
s=s[:a]+f+s[b:]
a=s.index('func runAuthority(');b=s.index('\n}\n',a)+2;f=s[a:b]
q='CodecReplay: *codecReplay}, Profile: *profile'
assert f.count(q)==1;f=f.replace(q,'CodecReplay: *codecReplay}, ExplicitNoGenericForms: *noRep && *noDelta, Profile: *profile',1)
s=s[:a]+f+s[b:]
Path(sys.argv[2]).write_text(s)
