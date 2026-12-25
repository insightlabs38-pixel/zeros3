import heapq,collections,pathlib,json,sys
root=pathlib.Path(sys.argv[1])
def bits(x):
 h=list(collections.Counter(x).values());heapq.heapify(h)
 if len(h)<=1:return 0
 n=0
 while len(h)>1:
  a,b=heapq.heappop(h),heapq.heappop(h);n+=a+b;heapq.heappush(h,a+b)
 return n
for d in json.loads((root/'manifest.json').read_text()):
 x=(root/d['file']).read_bytes()
 e=[(v>>3)&15 for v in x];sm=[((v>>7)<<3)|(v&7) for v in x]
 joint=bits(x);split=bits(e)+bits(sm);fixed=bits(e)+4*len(x)
 print(d['file'],f'joint_bits_per_symbol={joint/len(x):.4f}, split_bits_per_symbol={split/len(x):.4f}, exponent_plus_fixed={fixed/len(x):.4f}, hypothetical_joint_256B_lengths={(joint+7)//8+256}, hypothetical_split_32B_lengths={(split+7)//8+32}')
