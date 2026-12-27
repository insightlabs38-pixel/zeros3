from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func (p *RecoveryPlan) compare(');b=s.index('// recoveryShort names',a);f=s[a:b]
old='''	diff := func(what, got, want string) {
		if got != want {
			c.Different = append(c.Different, fmt.Sprintf("%s: %s, the plan's %s", what, cmp.Or(got, "none"), cmp.Or(want, "none")))
		}
	}'''
new='''	diff := func(what, got, want string) {
		if d:=recoverySettingDifference(what,got,want,func(x string)string{return x});d!=""{c.Different=append(c.Different,d)}
	}
	shortDiff := func(what,got,want string){
		if d:=recoverySettingDifference(what,got,want,recoveryShort);d!=""{c.Different=append(c.Different,d)}
	}'''
assert f.count(old)==1
f=f.replace(old,new)
f=f.replace('diff("bucket "+b.Name+" lifecycle", recoveryShort(x.Lifecycle), recoveryShort(b.Lifecycle))','shortDiff("bucket "+b.Name+" lifecycle", x.Lifecycle, b.Lifecycle)')
f=f.replace('diff("tier policy", recoveryShort(got.Settings.TierPolicy), recoveryShort(p.Settings.TierPolicy))','shortDiff("tier policy", got.Settings.TierPolicy,p.Settings.TierPolicy)')
needle='''		if x.Copies {
			cl += " segment-copies"
		}'''
assert f.count(needle)==1
f=f.replace(needle,needle+'''
		if x.Domains>0 && x.Shared {
			cl+=" shared-device-permitted"
		}''')
s=s[:a]+f+'''// Compare the full canonical value, and only then render a concise diagnostic.
// Human-readable shortened digests are never recovery equality predicates.
func recoverySettingDifference(what,got,want string,render func(string)string)string{
 if got==want{return ""}
 return fmt.Sprintf("%s: %s, the plan's %s",what,cmp.Or(render(got),"none"),cmp.Or(render(want),"none"))
}

'''+s[b:]
Path(sys.argv[2]).write_text(s)
