import json, sys
P=json.load(open(sys.argv[1])); C=json.load(open(sys.argv[2]))
print(f"{'file':22s} {'bytes':>11s} {'pin new':>11s} {'cand new':>11s} {'chunks pin':>10s} {'cand':>6s}")
for p,c in zip(P['steps'],C['steps']):
    print(f"{p['file']:22s} {p['bytes']:11d} {p['added']:11d} {c['added']:11d} {p['chunks_after']:10d} {c['chunks_after']:6d}")
