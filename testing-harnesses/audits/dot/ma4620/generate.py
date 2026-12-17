from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
old='''	if n := len(next.Released) - remoteReleasedKeep; n > 0 {
		// Tombstones only refuse an id's reuse; ids are time-ordered and
		// random, so the oldest go first and the registry stays bounded.
		next.Released = slices.Delete(next.Released, 0, n)
	}'''
assert s.count(old)==1
s=s.replace(old,'	next.Released = trimReleased(next.Released, remoteReleasedKeep, id)',1)
i=s.index('type remoteRegistry struct {')
new='''// trimReleased keeps the recently acknowledged release available for a
// retry even when its backup ID predates all other release tombstones.
// The registry retains ID order for binary search, not release time order.
func trimReleased(owned []remoteReleased, limit int, acknowledged string) []remoteReleased {
	n := len(owned)-limit
	if n <= 0 {
		return owned
	}
	older := func(a, b remoteReleased) int {
		// Keep the just-acknowledged ID through this trim, including when
		// the clock did not advance or the event timestamps are equal.
		switch {
		case a.ID == acknowledged && b.ID != acknowledged:
			return 1
		case b.ID == acknowledged && a.ID != acknowledged:
			return -1
		}
		if c := strings.Compare(a.Released,b.Released); c != 0 {
			return c
		}
		return strings.Compare(a.ID,b.ID)
	}
	if n == 1 {
		i := 0
		for j:=1; j<len(owned); j++ {
			if older(owned[j],owned[i]) < 0 {
				i=j
			}
		}
		return slices.Delete(owned,i,i+1)
	}
	slices.SortFunc(owned,older)
	owned=slices.Delete(owned,0,n)
	slices.SortFunc(owned,func(a,b remoteReleased)int{return strings.Compare(a.ID,b.ID)})
	return owned
}

'''
b.write_text(s[:i]+new+s[i:])
