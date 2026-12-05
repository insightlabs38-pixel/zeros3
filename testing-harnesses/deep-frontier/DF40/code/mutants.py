import subprocess, sys, json, shutil
src='/home/user/zeros3/zeros3.go'
orig=open(src).read()
M=[
 ("segment-digest-skipped", "	if !bytes.Equal(h.Sum(nil), s.meta.SHA[:]) {\n		return sealDamage(\"segment %s: SHA-256 differs", "	if false && !bytes.Equal(h.Sum(nil), s.meta.SHA[:]) {\n		return sealDamage(\"segment %s: SHA-256 differs"),
 ("block-crc-skipped", "if crc32.Checksum(out, castagnoliTable) != e.crc {", "if false && crc32.Checksum(out, castagnoliTable) != e.crc {"),
 ("punch-before-descriptor", "	fireTestHook(hookSealBeforeDescriptor)\n", "	punchHole(j.log.f, 0, limit&^4095)\n	fireTestHook(hookSealBeforeDescriptor)\n"),
 ("compact-gate-removed", "if !s.formatSnapshot().compactPutAllowed() {", "if false {"),
 ("compact-fence-skipped", "			if !s.writeBinaryJournal {\n				// The fence", "			if false {\n				// The fence"),
 ("tail-state-misbound", "to >= d.End", "to > d.End"),
 ("descriptor-hole-check-off", "} else if data, err := f.Seek(0, seekData); err == nil && data > 0 {", "} else if data, err := f.Seek(0, seekData); false && err == nil && data > 0 {"),
 ("unseal-dense-before-verify", "		if err := os.Rename(tmp, path); err != nil {\n			return rep, err\n		}\n		if err := syncDir(jdir); err != nil {\n			return rep, err\n		}\n		fireTestHook(hookUnsealDenseInstalled)", "		if err := os.Rename(tmp, path); err != nil {\n			return rep, err\n		}\n		punchHole(mustOpenRW(path), 0, 4096)\n		if err := syncDir(jdir); err != nil {\n			return rep, err\n		}\n		fireTestHook(hookUnsealDenseInstalled)"),
 ("seal-index-not-checked-against-chain", "	d.End, d.LastSeq, d.LastCRC = limit, seq, crc\n", "	d.End, d.LastSeq, d.LastCRC = limit, seq, crc^1\n"),
]
sel=sys.argv[1:] 
res={}
for name,a,b in M:
    if sel and name not in sel: continue
    s=orig
    if b is None: 
        res[name]="manual"; continue
    if s.count(a)!=1:
        res[name]="anchor-count-%d"%s.count(a); continue
    s=s.replace(a,b)
    if 'mustOpenRW' in b:
        s+='\nfunc mustOpenRW(p string) *os.File { f, _ := os.OpenFile(p, os.O_RDWR, 0); return f }\n'
    open(src,'w').write(s)
    try:
        p=subprocess.run(['go','test','-count=1','-run','TestDF40(SealRoundTrip|SealDamageRefuses|CompactFrames|SealKill|ReopenReadsLittle)$','.'],cwd='/home/user/zeros3',capture_output=True,text=True,timeout=900)
        out=p.stdout+p.stderr
        fails=[l.strip() for l in out.splitlines() if l.strip().startswith('--- FAIL') or 'build failed' in l]
        res[name]=("KILLED " if p.returncode!=0 else "SURVIVED ")+"; ".join(fails[:4])
    finally:
        open(src,'w').write(orig)
    print(name, res[name], flush=True)
json.dump(res,open('/tmp/claude-0/s/730272975276/scratchpad/mut/result-%s.json'%('-'.join(sel) or 'all'),'w'),indent=1)
