# MA3219: Negative idle expiry memo

Test-only runner-local memo saves the earliest matching initiation
only for a negative scan. Compare the exact store, journal offset and
sequence, and rule; recalculate the existing strict UTC cutoff
every check. An eligible cold scan still returns early. Real expiry
uses the untouched path and writes the same journal records.

Normal and race decisions matched stock before/equal/after midnight,
when the clock went backwards, after real create, part replacement
and abort, with another bucket and prefix, and following reopen.
An old session and a younger same-key session separated correctly.

Three-repeat method medians: quiet 65,536-row young roster 4.47 ms
stock, 3.40 ms cold memo, 46 ns warm; other-bucket 1.40 ms / 1.35 ms /
47 ns. With an eligible row near the start, 251/216/280 ns;
no benefit there. Stock times show outliers; exact warm replay
is a proof of avoided rows, not an end-to-end maintenance cost claim.

Retain as an optional experiment. At the normal one-hour interval
the measured saving is only a few milliseconds per quiet tick; a busy
server already bypasses idle probes. There is no new default, disk
format, or physical-reclamation claim. See LR881 and MA3221 separately.
