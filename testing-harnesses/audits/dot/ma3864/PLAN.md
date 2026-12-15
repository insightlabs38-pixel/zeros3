# MA3864: clean stateless CAR varint-width substitution
Isolate the geometry allocation removal independently from lazy CARv2
trailer construction and from retained fences. Change exactly three
length-only computations, preserving the existing byte producers.
Validate width at 0 and every power-of-two boundary through MaxUint64,
native v1/v2 control reads, public signed byte clips and whole replay,
producer stamp, normal/race and both Linux executables. No format,
cache-policy or budget change. Keep MA3836 as the paired pricing receipt.
