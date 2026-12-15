# MA3417: compare canonical representation identity using scratch

Start from MA3409's broader typed identity idea, but change only the
two comparison sites that currently build a hex string to compare it.
Encode to a fixed stack buffer and preserve exact lowercase identity
equality; don't broaden JSON compatibility by accepting uppercase
where the incumbent did not. Keep every hash, feature and root check.
Price the comparison separately and require actual representation,
authority graph and snapshot reachability parity under race. Do not
infer whole verify/GC speed or replace the digest format.
