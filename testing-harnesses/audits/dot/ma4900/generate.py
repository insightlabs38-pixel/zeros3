from pathlib import Path
import sys

a,b=map(Path,sys.argv[1:])
s=a.read_text()
def once(text,old,new):
    assert text.count(old)==1,old
    return text.replace(old,new)
i=s.index("type nativeReplWindow struct")
j=s.index("\n// printNsReplicateSummary",i)
m=s[i:j]
m=once(m,"skipped      []syncObjectDescriptor",
       """// Unchanged entries are consumed only as accounting after the
	// other objects in this window have transferred and committed.
	skippedCount, skippedChunks int
	skippedBytes int64""")
m=once(m,"w.skipped = append(w.skipped, desc)","""w.skippedCount++
				w.skippedBytes += desc.Size
				w.skippedChunks += len(desc.Chunks)""")
m=once(m,"""	for _, desc := range w.skipped {
		result.Replicated++
		result.Stats.LogicalBytes += desc.Size
		result.Stats.TotalChunks += len(desc.Chunks)
		result.Stats.ChunksReused += len(desc.Chunks)
		result.Stats.Unchanged++
	}""","""	result.Replicated += w.skippedCount
	result.Stats.LogicalBytes += w.skippedBytes
	result.Stats.TotalChunks += w.skippedChunks
	result.Stats.ChunksReused += w.skippedChunks
	result.Stats.Unchanged += w.skippedCount""")
b.write_text(s[:i]+m+s[j:])
