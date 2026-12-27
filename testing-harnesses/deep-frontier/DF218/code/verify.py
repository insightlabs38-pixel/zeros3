"""verify.py DIR [PLAN]: a corpus generation as files (zeros3 tree export), proved without zeros3: the root from the head, every page by its
SHA-256, every item by its SHA-256, every sample by its ID, the canonical order and the ends of pages. With PLAN (JSON of split, shuffle,
seed, epoch, window, rank, world) it prints the plan's sample IDs, one a line, as this reader orders them."""
import hashlib, json, os, sys

TARGET, MAX = 2048, 8192  # cpPageTarget, cpPageMax

def sha(b): return hashlib.sha256(b).hexdigest()

def root(head):
    h = hashlib.sha256(b"zeros3-corpus 1\n")
    h.update(b"split " + json.dumps(head["split"], separators=(",", ":"), ensure_ascii=False).encode() + b"\n")
    for p in head["pages"]: h.update(f"page {p['sha256']} {p['samples']}\n".encode())
    return h.hexdigest()

def sample_id(parts):
    h = hashlib.sha256(b"zeros3-sample 1\n")
    for name, data in sorted(parts):
        h.update(f"{name}\n{len(data)}\n".encode()); h.update(data)
    return h.hexdigest()

def load(d):
    head = json.load(open(os.path.join(d, "corpus.json")))
    assert head["format"] == "zeros3-corpus" and head["version"] == 1
    assert root(head) == head["root"], "the pages do not give the root"
    recs, items, n = [], {}, 0
    for p in head["pages"]:
        b = open(os.path.join(d, "pages", p["sha256"] + ".jsonl"), "rb").read()
        assert sha(b) == p["sha256"] and len(b) == p["bytes"], p
        lines = b.split(b"\n")
        assert lines[-1] == b""
        its = json.loads(lines[0])["items"]
        page = [json.loads(l) for l in lines[1:-1]]
        assert len(page) == p["samples"] and page[0]["id"] == p["first_id"]
        for r in page:
            r["parts"] = [(name, its[i], off, ln) for name, i, off, ln in r["parts"]]
            r["at"] = min(it["path"] for _, it, _, _ in r["parts"])
            for _, it, _, _ in r["parts"]: items[it["path"]] = it
            recs.append(r)
        assert page[0]["at"] == p["first"]
    return head, recs, items

def ends(i): return int(i[:16], 16) % TARGET == 0

def check(d):
    head, recs, items = load(d)
    for a, b in zip(recs, recs[1:]): assert a["at"] <= b["at"], "order"
    counts, k = [], 0  # the pages are those that the samples make
    for r in recs:
        k += 1
        if ends(r["id"]) or k >= MAX: counts.append(k); k = 0
    if k: counts.append(k)
    assert counts == [p["samples"] for p in head["pages"]], "ends of pages"
    data = {}
    for p, it in items.items():
        b = open(os.path.join(d, "data", p), "rb").read()
        assert len(b) == it["size"] and sha(b) == it["sha256"], p
        data[p] = b
    total = 0
    for r in recs:
        parts = [(name, data[it["path"]][off:off + ln]) for name, it, off, ln in r["parts"]]
        assert sample_id(parts) == r["id"], r["key"]
        total += sum(ln for _, _, _, ln in r["parts"])
    assert (len(recs), total, len(items), sum(i["size"] for i in items.values())) == (head["samples"], head["bytes"], head["items"], head["item_bytes"])
    return head, recs

def split_of(head, r):
    sp = head["split"]
    if sp.get("by") == "hash":
        tot = sum(p["weight"] for p in sp["parts"])
        u = int(sha(("zeros3-split\x00" + sp.get("seed", "") + "\x00" + r["id"]).encode())[:16], 16) % tot
        for p in sp["parts"]:
            if u < p["weight"]: return p["name"]
            u -= p["weight"]
    if sp.get("by") == "dir":
        p = r["at"]
        for s in head["sources"]:
            if s.get("name") and p.startswith(s["name"] + "/"): p = p[len(s["name"]) + 1:]; break
        return p.split("/")[0] if "/" in p else ""
    return ""

def key(plan, x): return int(sha(f"zeros3-order 1\x00{plan.get('seed','')}\x00{plan.get('epoch',0)}\x00{x}".encode())[:16], 16)

def order(head, recs, plan):
    want = lambda r: not plan.get("split") or split_of(head, r) == plan["split"]
    shuffle, w = plan.get("shuffle", "none"), plan.get("window") or 8
    if shuffle == "global":
        l = [r for r in recs if want(r)]
        l = [r for _, _, r in sorted((key(plan, r["id"]), i, r) for i, r in enumerate(l))]
    elif shuffle == "window":
        pages, at = [], 0
        for i, p in enumerate(head["pages"]):
            pages.append((key(plan, "page\x00" + p["first_id"]), i, [r for r in recs[at:at + p["samples"]] if want(r)])); at += p["samples"]
        pages.sort(key=lambda x: (x[0], x[1])); l = []
        for k in range(0, len(pages), w):
            win = [r for p in pages[k:k + w] for r in p[2]]
            l += [r for _, _, r in sorted((key(plan, r["id"]), i, r) for i, r in enumerate(win))]
    else:
        l = [r for r in recs if want(r)]
    world, rank = plan.get("world") or 1, plan.get("rank", 0)
    return l[rank::world]

if __name__ == "__main__":
    head, recs = check(sys.argv[1])
    if len(sys.argv) > 2:
        for r in order(head, recs, json.loads(sys.argv[2])): print(r["id"])
    else:
        print(json.dumps({"ok": True, "root": head["root"], "samples": len(recs), "pages": len(head["pages"])}))
