from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
start=s.index('func commitRegistry(')
end=s.index('\n}',start)
f=s[start:end]
needle='	m.PendingGeneration, m.PendingSHA = next.Generation, next.Sum'
new='''	// The read-back and recovery path use the same metadata limit. Do not
	// persist an intent or replace the last readable registry if it cannot fit.
	if len(data) > remoteRegistryMaxBytes {
		return fmt.Errorf("remote registry: next generation is %d bytes, over the %d-byte read-back limit; registry unchanged", len(data), remoteRegistryMaxBytes)
	}
'''+needle
assert f.count(needle)==1
b.write_text(s[:start]+f.replace(needle,new)+s[end:])
