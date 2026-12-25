import math,collections,json,pathlib,sys
root=pathlib.Path(sys.argv[1])
def entropy(xs):
 c=collections.Counter(xs);n=sum(c.values());return -sum(k/n*math.log2(k/n) for k in c.values())
for d in json.loads((root/'manifest.json').read_text()):
 x=(root/d['file']).read_bytes();e=[(v>>3)&15 for v in x];sm=[((v>>7)<<3)|(v&7) for v in x]
 h=entropy(x);a=entropy(e);b=entropy(sm)
 print(d['file'],f'joint={h:.4f} exponent={a:.4f} signmantissa={b:.4f} independent={a+b:.4f} lost_correlation={a+b-h:.4f}', 'unique',len(set(x)))
