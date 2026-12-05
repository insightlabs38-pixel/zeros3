import pathlib, re, sys

print("corpus\trepeat\ttargetMiB\tbudgetMiB\torder\tseal\tepoch\tphase\tallocB\tpackAllocB\tfiles\tsealed\tpackedB\tliveB\tdeadB\tmixed\tfullyDead\topenB\tsizes\tcandidate\tdeferred\tsourceB\tdeferredB\twrittenB\tretired\treclaimedB\tpending\tsigned")
fields="allocB packAllocB files sealed packedB liveB deadB mixed fullyDead openB sizes".split()
counts="candidate deferred sourceB deferredB writtenB retired reclaimedB pending".split()
for fn in sorted(pathlib.Path(sys.argv[1]).glob("*.log")):
    s = fn.read_text()
    if "--- PASS: TestLR24SegmentRetention" not in s:
        raise ValueError(f"run did not pass: {fn.name}")
    prefix = fn.stem.split(".")
    for line in s.splitlines():
        m = re.search(r" LR24(STAGE|PASS|IDENTITY) (.*)$", line)
        if not m:
            continue
        typ, data = m.groups()
        x = dict(re.findall(r"(\w+)=(\[[^\]]*\]|[^ ]+)", data))
        if typ == "STAGE":
            row = [x["epoch"], x["phase"], *(x[k] for k in fields), *([""]*9)]
        elif typ == "PASS":
            row = [x["epoch"], "pass"+x["pass"], *([""]*11), *(x[k] for k in counts), ""]
        else:
            row = ["", "identity", *([""]*19), x["signed"]]
        print("\t".join(prefix+row))
