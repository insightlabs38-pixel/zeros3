from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
x='func readBundleManifests(hr io.Reader, refs []bundleManifestRef, emit func(uuid string, data []byte) error)'
assert s.count(x)==1
s=s.replace(x,x[:-1]+', foldHint bool)')
if 'var ma220ReadFold bool' in s:
    s=s.replace('var ma220ReadFold bool','var ma220ReadFold bool\nvar ma220HintGate bool',1)
    s=s.replace('tried: !ma220ReadFold','tried: !ma220ReadFold || ma220HintGate && !foldHint')
else:
    s=s.replace('var inventory bundleInventory171','inventory := bundleInventory171{tried: !foldHint}',1 if s.index('var inventory bundleInventory171')>s.index(x[:len('func readBundleManifests')]) else 0)
    if 'tried: !foldHint' not in s:
        i=s.index('func readBundleManifests(')
        s=s[:i]+s[i:].replace('var inventory bundleInventory171','inventory := bundleInventory171{tried: !foldHint}',1)
a='readBundleManifests(hr, refs, sink.manifest)'
b='readBundleManifests(hr, transferred, sink.manifest)'
assert s.count(a)==1 and s.count(b)==1
s=s.replace(a,a[:-1]+', hdr.chunks <= bundleFoldLimit171)').replace(b,b[:-1]+', hdr.chunks <= bundleFoldLimit171)')
Path(sys.argv[2]).write_text(s)
