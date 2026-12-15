# MA4030: clean direct output for authenticated ZN7 ranges

Port MA4014's copy removal alone, with no cache behavior change
or test mode in production. Public ReadRange still allocates
and owns its result; only the gated signed direct-range path
uses the exact authority reader destination. No bytes are
returned from a failed piece, and the EOF tail stays untouched.
Qualify native signed, whole, short EOF and wrong-size target
contracts, ordinary and race, one producer stamp, both Linux
builds, and forward/inverse patch identity. No latency criterion
from the allocation experiment, and no stacking with MA4016.
