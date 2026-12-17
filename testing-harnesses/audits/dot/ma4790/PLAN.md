# MA4790: predecessor copy cost in real publication units

Reassess the older MA3324 predecessor-tail lead independently on
DF123/124; do not reuse that producer stamp. The pinned current
publishUnit still concatenates the previous tail with the full
frame group to retain only its last 32 bytes. The trial changes
only exact 32+-byte suffix ownership and preserves the original
short-frame path, encode/HMAC, writes, durability and ack order.

Run authenticated 64/512-live-root DeleteObjects in fresh ext4
stores forced to use real publication units, rotating two stock
controls and one candidate. Require native journal delta, direct
pread equality of all 32 retained bytes, exact signed result and
history, and deep reopen in ordinary/race. Compare allocation, tail
capacity, journal growth, elapsed and the control span separately.
