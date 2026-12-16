#!/usr/bin/env python3
"""F44 workload generator: request traces from public local text (no private conversations, no user caches).

Each request is a list of token-id segments; segments are tokenized separately and concatenated, so a shared
segment gives an identical token prefix (the way a chat template joins turns). The text-retokenized ids are
recorded too, to show where a text prefix is not a token prefix.

usage: gen_workloads.py --split dev|held --tok MODELDIR --seed N --out spec.json
dev text:  Python stdlib docstrings (/usr/lib/python3.13/*.py) and zeros3 repo *.md (pin worktree)
held text: Go stdlib package docs ($GOROOT/src/**/doc.go) and /usr/share/common-licenses/*
"""
import argparse, glob, json, os, random, re

from tokenizers import Tokenizer


def paragraphs(split):
    out = []
    if split == "dev":
        for f in sorted(glob.glob("/usr/lib/python3.13/*.py")):
            src = open(f, encoding="utf-8", errors="replace").read()
            for m in re.finditer(r'"""(.*?)"""', src, re.S):
                out.append(m.group(1))
        for f in sorted(glob.glob("/home/user/f44/eng/*.md")):
            out += open(f, encoding="utf-8").read().split("\n\n")
    else:
        root = os.popen("go env GOROOT").read().strip()
        for f in sorted(glob.glob(root + "/src/**/doc.go", recursive=True)):
            src = open(f, encoding="utf-8", errors="replace").read()
            out += ["\n".join(l[3:] for l in blk.splitlines()) for blk in re.findall(r"(?:^// .*\n)+", src, re.M)]
        for f in sorted(glob.glob("/usr/share/common-licenses/*")):
            if os.path.isfile(f):
                out += open(f, encoding="utf-8", errors="replace").read().split("\n\n")
    out = [re.sub(r"[ \t]+", " ", p).strip() for p in out]
    return [p for p in out if 300 <= len(p) <= 3000]


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--split", required=True)
    ap.add_argument("--tok", required=True)
    ap.add_argument("--seed", type=int, required=True)
    ap.add_argument("--out", required=True)
    ap.add_argument("--scale", type=float, default=1.0)
    a = ap.parse_args()
    tok = Tokenizer.from_file(os.path.join(a.tok, "tokenizer.json"))
    rnd = random.Random(a.seed)
    pool = paragraphs(a.split)
    rnd.shuffle(pool)
    it = iter(pool)

    def text(ntok):  # concatenate paragraphs until >= ntok tokens
        s = ""
        while len(tok.encode(s).ids) < ntok:
            s += next(it) + "\n\n"
        return s

    def seg(s):
        return {"text": s, "ids": tok.encode(s).ids}

    S = lambda n: int(n * a.scale)
    reqs, fams = [], []

    def add(fam, rid, segs, parent=None, decode=0, cap=1900):
        segs = [dict(g) for g in segs]
        while sum(len(g["ids"]) for g in segs) > cap:  # keep within max positions: trim the tail segment
            over = sum(len(g["ids"]) for g in segs) - cap
            if len(segs[-1]["ids"]) > over:
                segs[-1]["ids"] = segs[-1]["ids"][:-over]
                segs[-1]["text"] = tok.decode(segs[-1]["ids"])
            else:
                segs.pop()
        ids = [i for g in segs for i in g["ids"]]
        txt = "".join(g["text"] for g in segs)
        reqs.append({"family": fam, "rid": rid, "parent": parent, "decode": decode, "segments": [g["ids"] for g in segs],
                     "ids": ids, "text_retok_prefix_equal": tok.encode(txt).ids == ids, "chars": len(txt)})

    # F1 shared system prompt + independent questions (chat / agent template)
    sysp = seg("System: you are a careful assistant. Answer from the reference below.\n\n" + text(S(480)))
    for q in range(6):
        add("shared-system", f"sys.q{q}", [sysp, seg("\nUser: " + text(S(48))[:400] + "\nAssistant:")], parent="sys.q0" if q else None)
    # F2 multi-turn conversation: each turn appends user + assistant text to the previous context
    turns = [seg("User: " + text(S(96)))]
    for k in range(5):
        add("multi-turn", f"conv.t{k}", list(turns), parent=f"conv.t{k-1}" if k else None)
        turns += [seg("\nAssistant: " + text(S(64))), seg("\nUser: " + text(S(64)))]
    # F3 RAG templates: instruction + 4 of 8 retrieved documents in varying order + question
    inst = seg("Use the documents to answer.\n")
    docs = [seg("<doc>" + text(S(160)) + "</doc>\n") for _ in range(8)]
    for r in range(6):
        pick = rnd.sample(range(8), 4) if r % 2 else sorted(rnd.sample(range(8), 4))
        add("rag", f"rag.{r}", [inst] + [docs[i] for i in pick] + [seg("Question: " + text(S(32))[:240])], parent="rag.0" if r else None)
    # F4 diverging forks: one long prefix, four branches of different lengths
    fp = seg(text(S(640)))
    for b in range(4):
        add("fork", f"fork.b{b}", [fp, seg(text(S(32 + 64 * b)))], parent="fork.b0" if b else None)
    # F5 sliding truncation: the same document window advanced from the front (positions shift)
    doc = [seg(text(S(64))) for _ in range(20)]
    for w in range(4):
        add("truncate", f"trunc.w{w}", doc[2 * w: 2 * w + 12], parent=f"trunc.w{w-1}" if w else None)
    # F6 long disjoint prompts
    for d in range(3):
        add("disjoint", f"disj.{d}", [seg(text(S(1536)))])
    # F7 decode traces: prefix + greedy decode (the producer appends generated tokens)
    for d in range(2):
        add("decode", f"dec.{d}", [seg(text(S(384)))], decode=S(64))
    json.dump({"split": a.split, "seed": a.seed, "tokenizer": a.tok, "pool_paragraphs": len(pool), "requests": reqs},
              open(a.out, "w"))
    for r in reqs:
        print(r["family"], r["rid"], len(r["ids"]), "parent", r["parent"], "retok_equal", r["text_retok_prefix_equal"])


if __name__ == "__main__":
    main()
