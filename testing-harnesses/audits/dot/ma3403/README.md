# MA3403: qualify the two selected client-side negotiation changes together

Compose MA3385 (validated empty reply, no membership index) and
MA3390 (binary request descriptors, no discarded hex) on exact
DF104/105. Producer stamping is checked with the original static
guard and ordinary suite; race keeps all seven runtime, signed,
and recovery groups, not a second static producer comparison.
Signed warm/cold, malformed framing and wire identity must hold.
This is an optional carry-forward patch on audit/dot only;
individual patches remain preferable when taking just one.

## Verified combined patch
Eight ordinary and seven runtime race groups passed, including
exact signed cold/warm negotiation, exact trailing-byte rejection,
30 binary-frame/validation controls, current directory sync and
replication recovery. The static producer identity passed ordinary
and the stamp guard. Both Linux cross-builds and inverse are exact.
The standalone MA3385, MA3390 and this combined patch are alternatives,
not three patches to apply together. No network latency claim.
