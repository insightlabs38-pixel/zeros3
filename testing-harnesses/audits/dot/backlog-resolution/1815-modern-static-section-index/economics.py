from math import ceil
# Explicit analytical sizing: 64B nominal line, packed ordinal-only
# and tag+ordinal lanes. No claim of allocator/RSS or actual k-PHF pilots.
for n in (16384,262144,1048576):
 for w in (16,32):
  wire=n*(w+32)
  for rec in (4,8,12):
   k=64//rec
   for alpha in (.8,.9,.95):
    lines=ceil(n/(k*alpha))
    # Round each bin to a full 64 bytes, not just payload.
    b=64*lines
    # One pilot byte per average 3 keys is a conservative explicit
    # budget for the simplified construction, not a k-PtrHash claim.
    pilots=ceil(n/3)
    print(n,w,rec,k,alpha,wire,b+pilots,round(100*(b+pilots)/wire,3))
