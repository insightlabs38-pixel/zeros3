# MA3910: clean reconstruction window scratch and lookup reduction
MA3892's independent arms show the cost of repeatedly looking up
fixed locations and allocating window sets. Precompute exactly the
same window bounds from the immutable locator snapshot and use one
bounded transient set across serial probe counts. No cached layout
estimate after the call or production policy change. Check independent
stock counts on actual packed families with repeated/missing probes
and uneven rank coverage, exact B5 physical relocation, producer
identity, normal/race, both Linux and inverse. Plan-time fixture only.
