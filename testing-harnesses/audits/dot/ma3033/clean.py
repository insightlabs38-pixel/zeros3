from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def sub(old,new,n=1):
 global s
 assert s.count(old)==n,(old,s.count(old));s=s.replace(old,new)
sub("var ma3031Early atomic.Bool\n\n","")
sub("bundlePlanRows{tried: !ma3031Early.Load()}","bundlePlanRows{}",2)
sub("var ma3032Lazy atomic.Bool\n\n","")
sub('''	if !ma3032Lazy.Load() {
		return bundleReadFull(r, p, fmt.Sprintf("chunk %x payload", sum))
	}
''',"")
sub("ma3032ReadPayload(","readBundlePayload(",3)
assert "ma3031" not in s and "ma3032" not in s
Path(sys.argv[2]).write_text(s)
