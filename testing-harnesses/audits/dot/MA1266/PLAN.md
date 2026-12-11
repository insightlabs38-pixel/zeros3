# MA1266: shape-changing native scan heap with an isolated origin

MA1254 shows transient retention in isolated synchronized size-class
bursts. Measure it with actual pack windows and a separate-process
loopback origin to exclude receiver reuse. Exercise short, mid and
wide physical packs in repeated phases while the ordinary charge
stays unchanged. Compare exact MA1236 clipped and stock-equivalent
branches; preserve normal Go GC in the primary arm and measure one
forced idle collection only as an attribution control. Distinguish
live slab capacity, client process heap and whole process RSS. Do not
infer a policy from synthetic explicit idle-cap costs alone.
