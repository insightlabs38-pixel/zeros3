from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
r=Path(__file__).resolve().parents[1]
helper=(r/'ma3604/helpers.inc').read_text().replace('ma3604WriteVersions','writeVersionsBounded').replace('asJSON,bounded bool','asJSON bool')
i=helper.index('\tvar rows []versionRow')
j=helper.index('\twrite:=',i)
helper=helper[:i]+'''	dst:=bufio.NewWriterSize(out,64<<10)
	flush:=dst.Flush
'''+helper[j:]
helper=helper.replace('get(i)','rowAt(i)')
assert 'bounded' not in helper and 'get(i)' not in helper
p='// runVersions implements '
assert s.count(p)==1
s=s.replace(p,helper+'\n'+p,1)
i=s.index('func runVersions(');j=s.index('// parseRetentionAge',i)
v=s[i:j]
p='\tvar rows []versionRow'
assert v.count(p)==1
v=v.replace(p,'''	if len(entries) >= 4096 {
		if err := writeVersionsBounded(os.Stdout, entries, cur, *asJSON); err != nil {
			log.Fatalf("zeros3: %v", err)
		}
		return
	}

'''+p,1)
b.write_text(s[:i]+v+s[j:])
