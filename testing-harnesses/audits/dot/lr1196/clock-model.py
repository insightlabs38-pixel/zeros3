"""Discrete wake quantization example, NOT a kernel or measured timing model."""
def qceil(t,q):
    return ((t+q-1)//q)*q

def times(size,rate,quantum=1_000_000,slab=16<<10):
    rounded=anchored=deadline=0
    for a in range(0,size,slab):
        ticks=(min(slab,size-a)*8000+rate-1)//rate
        rounded=qceil(rounded+ticks,quantum)
        deadline+=ticks
        anchored=max(anchored,qceil(deadline,quantum))
    return rounded/1e6,anchored/1e6
for r in (100,400,1000):
    for size in (144452,61633):
        print(r,size,*times(size,r))
assert times(144452,1000)==(9.,2.)
assert times(61633,1000)==(4.,1.)
