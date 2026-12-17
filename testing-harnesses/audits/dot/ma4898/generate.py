from pathlib import Path
import sys

a,b=map(Path,sys.argv[1:]);s=a.read_text()
def once(t,old,new):
    assert t.count(old)==1,old
    return t.replace(old,new)

i=s.index("type nativeReplWindow struct")
j=s.index("\n// printNsReplicateSummary",i)
m=s[i:j]
m=once(m,"skipped      []syncObjectDescriptor","skipped      []syncObjectDescriptor\n\tskipBytesMA4898 int64\n\tskipCountMA4898, skipChunksMA4898 int")
m=once(m,"w.skipped = append(w.skipped, desc)",'''if compactSkipWindowMA4898.Load() {
					w.skipCountMA4898++
					w.skipBytesMA4898 += desc.Size
					w.skipChunksMA4898 += len(desc.Chunks)
				} else {
					w.skipped = append(w.skipped, desc)
				}''')
m=once(m,"\tfor _, desc := range w.skipped {",'''	result.Replicated += w.skipCountMA4898
	result.Stats.LogicalBytes += w.skipBytesMA4898
	result.Stats.TotalChunks += w.skipChunksMA4898
	result.Stats.ChunksReused += w.skipChunksMA4898
	result.Stats.Unchanged += w.skipCountMA4898
	for _, desc := range w.skipped {''')
s=s[:i]+m+s[j:]
s+="\nvar compactSkipWindowMA4898 atomic.Bool\n"
b.write_text(s)
