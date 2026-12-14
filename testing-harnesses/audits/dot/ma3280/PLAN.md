# MA3280: Allocate waiter state only when a real proof joins

MA3274 found natural sharing on only a few cells. The eager
prototype allocates a channel and a heap flight even for unrelated
misses. Test a lazy pending-map entry with nil meaning a leader
with no waiting callers; create the channel only upon a join.
Publish success to the existing LRU and retire the flight under the
same lock without sharing failed reads. No widened sharing scope.

Retain the forced overlap and failed leader controls, plus the
owner's real DF97 deep proof contract. In native runs compare stock,
eager, lazy and duplicate-stock against genuine shared pins,
disjoint pins and a migrated graph. Count actual read entries and
total allocation separately; keep changes held if lazy disjoint
overhead exceeds demonstrated shared benefit.
