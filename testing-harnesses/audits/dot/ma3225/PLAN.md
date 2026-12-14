# MA3225: Expiry groups versus real foreground PUTs

After MA3221 proves actual ordered durability, compare widths 1, 4, 16
and duplicate 1 under signed foreground writes. Run the same J2 split
journal with native behavior and an explicit added 1.2 ms journal-sync
delay, not a WAN or device claim. Use fixed signed arrivals, both
client p95 and scheduled tail, and exact ETags, full readbacks, remaining
upload count and maintenance finish. Inject cancellation exactly during
an append to measure the possible committed group remainder.
