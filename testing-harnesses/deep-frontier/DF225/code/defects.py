import subprocess, sys, shutil
F='zeros3_state_dev.go'
orig=open(F).read()
muts=[
 ("time order ignored", "if byTime && l.time != o.time {", "if false && byTime && l.time != o.time {"),
 ("lateness boundary", "r.time < *a.watermark-*a.sp.Lateness", "r.time <= *a.watermark-*a.sp.Lateness"),
 ("old runs' ids not looked up", "if len(ids) > 0 && a.seen != nil {", "if false && len(ids) > 0 && a.seen != nil {"),
 ("id set says no", "_, found := slices.BinarySearch(ix.idVals, want)\n\treturn found", "_, found := slices.BinarySearch(ix.idVals, want)\n\treturn found && false"),
 ("merge drops late counts", "\tw.late += o.late\n", "\n"),
 ("decimal sum misaligned", "\te := min(d.e, o.e)\n\tm := d.scaled(e)", "\te := max(d.e, o.e)\n\tm := d.scaled(e)"),
 ("merge: newer latest always wins", "\t\tif n.wins(&o, sp.byTime()) {\n\t\t\treturn nw, nil", "\t\tif true || n.wins(&o, sp.byTime()) {\n\t\t\treturn nw, nil"),
 ("suffix: newer record always replaces", "if o, err := decodeStateLatest(cur); err == nil && !n.wins(&o, a.sp.byTime()) {", "if o, err := decodeStateLatest(cur); err == nil && false && !n.wins(&o, a.sp.byTime()) {"),
 ("hash state not carried", "if err != nil || h.(encoding.BinaryUnmarshaler).UnmarshalBinary(st) != nil {", "if err != nil {"),
 ("retention deletes kept runs", "kept[name] || gen > cat.last", "gen > cat.last"),
 ("watermark not kept across builds", "watermark: next.Watermark, delta:", "watermark: nil, delta:"),
 ("window min not updated", "\t\tif v.cmp(&w.min) < 0 {\n\t\t\tw.min.m.Set(&v.m)", "\t\tif v.cmp(&w.min) < -1 {\n\t\t\tw.min.m.Set(&v.m)"),
 ("unkeyed records still register ids", "\tif !ok || len(key) > stateMaxKey || len(id) > stateMaxKey {\n\t\ta.counts.Unkeyed++\n\t\treturn\n\t}", "\tif !ok || len(key) > stateMaxKey || len(id) > stateMaxKey {\n\t\ta.counts.Unkeyed++\n\t\tif id != nil { a.pending = append(a.pending, stateRecord{off: off, id: bytes.Clone(id), key: nil}) }\n\t\treturn\n\t}"),
]
for name, a, b in muts:
    if orig.count(a)!=1:
        print("SKIP(not unique)", name, orig.count(a)); continue
    open(F,'w').write(orig.replace(a,b))
    r=subprocess.run(["go","test","-run","TestDF225(State|Decimals)","-count=1","."],capture_output=True,text=True)
    out=(r.stdout+r.stderr)
    line=[l for l in out.splitlines() if 'zeros3_df225_test.go' in l or 'build failed' in l or 'panic' in l][:1]
    print(("CAUGHT" if r.returncode!=0 else "MISSED"), name, "|", (line[0].strip()[:150] if line else ""))
    sys.stdout.flush()
open(F,'w').write(orig)
