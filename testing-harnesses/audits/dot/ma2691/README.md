# MA2691: alternate the wide compact-manifest comparison

Same MA2685 engine and 24,576-occurrence compact fixture. One compiled
Go test binary, separate processes, nine pairs with alternating order,
250 ms per measurement. The MA2683 one-pass reader was faster in seven of
nine pairs; the median pair ratio was 0.807. Its two slow outliers reached
2.31× and 2.62× their stock pair, and one stock run was also sharply slow.

The prior apparent 15% compact median regression did not reproduce under
the alternating schedule. It is not defensible to claim a universal compact
speedup either. Both arms allocated about 7.91 MB per operation.
See the exact receipt in `raw/summary.json` and per-pair transcript.
