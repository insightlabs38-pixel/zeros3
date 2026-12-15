# MA3976: reservation between stage checks reproduced

The real stock control had 24 KiB of advertised stage headroom.
The guarded candidate first saw 72 KiB. After stock's fit checked
that room and before candidate fit, the actual space gate
accepted a 48 KiB in-flight reservation. The reservation remained
live through the real local maintenance work; only advertised
free bytes were controlled, with no disk-filling fixture.

Both arms reopened to exact survivors, 446,680 B retained packs,
928 ext4 blocks (512-byte units), and 16,600 B written. Ordinary
and race prove the controlled late-pressure case: guard returned
to freshly checked stock instead of reusing an older feasible
selection. Existing floor semantics and hard budget stay intact.

This does not cover arbitrary concurrent timing or cost, and
does not promote the selector to default. MA3964 covers the
fixed-headroom table; MA3950 records the original reversal.
