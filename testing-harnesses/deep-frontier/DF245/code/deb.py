# deb.py DIR OUT: Debian Packages files (snapshot.debian.org) as JSON lines of records: {"key": package, "value": {...}}, one file per day
import sys, lzma, json, glob, os
d, out = sys.argv[1:3]
os.makedirs(out, exist_ok=True)
for f in sorted(glob.glob(d + "/*.xz")):
    n = 0
    with lzma.open(f, "rt", encoding="utf-8") as r, open(os.path.join(out, os.path.basename(f)[:-3] + ".jsonl"), "w") as w:
        cur, last = {}, None
        def flush():
            if not cur: return 0
            v = {"version": cur["Version"], "section": cur.get("Section"), "priority": cur.get("Priority"), "maintainer": cur.get("Maintainer"),
                 "arch": cur.get("Architecture"), "size": int(cur["Size"]), "sha256": cur.get("SHA256"), "summary": cur.get("Description"),
                 "depends": cur.get("Depends")}
            if "Installed-Size" in cur: v["installed"] = int(cur["Installed-Size"])
            if "Source" in cur: v["source"] = cur["Source"].split(" ")[0]
            if v["depends"] is None: del v["depends"]
            w.write(json.dumps({"key": cur["Package"], "value": v}, separators=(",", ":")) + "\n")
            return 1
        for line in r:
            if line == "\n":
                n += flush(); cur = {}
            elif line[0] not in " \t":
                k, _, x = line.partition(":"); cur[k] = x.strip()
        n += flush()
    print(f, n)
