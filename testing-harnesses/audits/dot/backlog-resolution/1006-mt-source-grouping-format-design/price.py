# Exact incumbent descriptor field-size arithmetic with an explicitly hypothetical
# version-2 one-byte per-MT-segment group field; not a wire encoder or format.
def uv(n):
 k=1
 while n>=128:n>>=7;k+=1
 return k
def states(size,position=624):
 return ((position+(size-1)//4)//624)//210
STATE=2496; LIMIT=256<<10; RECIPE_LIMIT=192<<10; RECORD=96
def price(sizes,g):
 # one version byte either way; v1 if group16, hypothetical v2 otherwise.
 recipe=4+1+uv(len(sizes))+32
 members=[]
 for n in sizes:
  # raw MT segment: kind, size/skip, generator/output, position, state.
  recipe+=1+uv(n)+uv(0)+2+uv(624)+STATE+(g!=16)
  k=states(n)
  members.extend(min(g,k-i)*STATE for i in range(0,k,g))
 descriptor=4+1+1+uv(sum(sizes))+uv(len(members))+sum(33+uv(n) for n in members)+uv(recipe)+recipe+uv(0)
 cost=sum(members)+len(members)*RECORD+descriptor+RECORD+512
 return recipe,len(members),descriptor,cost,descriptor<=LIMIT and recipe<=RECIPE_LIMIT
print("geometry\tlogical_bytes\tgroup\trecipe_bytes\tmembers\tdescriptor_bytes\tnative_conservative_cost\tfits")
for label,sizes in [('16MiB',[16<<20]),('128MiB',[128<<20]),('1GiB',[1<<30]),('5GiB',[5<<30]),('64x64MiB',[64<<20]*64),('48x64MiB',[64<<20]*48)]:
 for g in [1,2,4,8,16]:
  print(label,sum(sizes),g,*price(sizes,g),sep='\t')
