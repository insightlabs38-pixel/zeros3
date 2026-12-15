# MA3766: exact concurrent root incarnation gate

On the clean MA3752 stamp, a reader was forced to observe a signature
while a writer had published a new incarnation and was still active.
Independent writers continued replacement, drop and eviction pressure.
The reader may miss but never gets a stale pointer for the requested
signature. At quiescence, every live root kept exactly one valid order
ticket; total cache charge and bounded retired tickets matched.

Ordinary and race passed, with 7,851 and 7,113 observed concurrent
exact hits respectively. This is concurrency and identity evidence,
not a timing or signed service workload.
