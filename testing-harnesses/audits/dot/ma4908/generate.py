from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
i=s.index("func planNativeReplWindow")
j=s.index("// runNativeReplWindow",i)
m=s[i:j]
old="""	control, err := json.Marshal(nativeBatchEnvelope[syncCommitRequest]{Version: nativeBatchVersion, Items: w.commits})
	if err != nil {
		return err
	}
	if len(control) > maxNativeBatchBytes {
		return errNativeBatchSize
	}"""
assert m.count(old)==1
m=m.replace(old,"""	if boundedNativeCommitSizingMA4908.Load() && useNativeCommitSizingMA4908(w.commits) {
		est, accounted := exactNativeCommitEnvelopeMA4908(w.commits)
		if !accounted {
			buf, err := json.Marshal(nativeBatchEnvelope[syncCommitRequest]{Version: nativeBatchVersion, Items: w.commits})
			if err != nil { return err }
			est = len(buf)
		} else {
			nativeSizingHitsMA4908.Add(1)
		}
		if est > maxNativeBatchBytes {return errNativeBatchSize}
	} else {
"""+old+"""
	}""")
s=s[:i]+m+s[j:]
s+="""

var boundedNativeCommitSizingMA4908 atomic.Bool
var nativeSizingHitsMA4908 atomic.Int64

// Do not marshal separate metadata headers on small windows. Count only
// slice lengths; no traversal of references until the guarded branch.
func useNativeCommitSizingMA4908(items []syncCommitRequest) bool {
    left := 1024
    for i := range items {
        if len(items[i].Chunks) >= left { return true }
        left -= len(items[i].Chunks)
    }
    return false
}

// The planner already authenticated and normalized every emitted chunk
// digest and validated its positive length. Only such chunks may enter
// this accounting path. JSON header, including escapes and omitted
// fields, goes through the same typed encoder as the original sender.
func exactNativeCommitEnvelopeMA4908(items []syncCommitRequest) (int,bool) {
	if items==nil {return len(`{"version":3,"items":null}`),true}
	version := strconv.Itoa(nativeBatchVersion)
	n := len(`{"version":`)+len(version)+len(`,"items":[]}`)+max(0,len(items)-1)
	var digits [24]byte
	for _, item:=range items {
		refs:=item.Chunks
		item.Chunks=nil
		h,err:=json.Marshal(item)
		if err!=nil || !bytes.Contains(h,[]byte(`,"chunks":null,`)){return 0,false}
		n+=len(h)
		if refs==nil {continue}
		n+=len("[]")-len("null")+max(0,len(refs)-1)
		for _,c:=range refs {
			if len(c.SHA256)!=64 || c.Length<=0 || c.Length>maxSyncChunkBytes{return 0,false}
			n+=len(`{"sha256":"`)+64+len(`","length":`)+len(strconv.AppendInt(digits[:0],c.Length,10))+len("}")
		}
	}
	return n,true
}
"""
# Nil items still needs exact version width if this producer evolves.
s=s.replace('if items==nil {return len(`{"version":3,"items":null}`),true}', 'if items==nil {return len(`{"version":`)+len(strconv.Itoa(nativeBatchVersion))+len(`,"items":null}`),true}')
b.write_text(s)
