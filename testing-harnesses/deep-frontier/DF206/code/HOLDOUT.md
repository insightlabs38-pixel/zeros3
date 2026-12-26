# DF206: held-out comparison, written before the data was fetched

Development data: sympy 1.12 and 1.13.3 (wheels, unpacked). Held out: Django 5.1.3 to 5.2, networkx 3.3 to 3.4.2, botocore 1.35.50 to 1.35.90.

One server (loopback) holds the older release below s3://app/site/. It is to hold the newer one, exactly. Every arm starts from a copy of the same store; three
rounds, arms interleaved, medians. Every key and byte is compared at the end.

- **place**: `sync` of the directory in place, then DeleteObjects of what the release does not have. What there was before stages without preparation.
- **hand**: `sync` of the whole directory below another prefix, then one transaction that replaces the served prefix (DF188).
- **stage**: `stage create`, `put -mirror`, `check`, `commit`.
- **archive**: the newer release comes as a snapshot in an archive: `archive import -endpoint`, `snapshot restore` below another prefix (it refuses
  names that hold something else), then the transaction of hand.
- **stage-archive**: the same archive: `stage import -mirror`, `check`, `commit`.

Measured: time until everything is ready to be decided, time of the decision, the client's bytes sent, the server's written bytes (/proc/PID/io), the store's
bytes before the decision and after `gc` and `repack`, looks of a poller that found neither release (mixed), and the wire bytes of the run
that follows a SIGKILL of the server half way.

Expected:
1. stage and stage-archive: no look finds a mixed state; place is found mixed.
2. The decision takes under 100 ms and under a fifth of what place takes in all.
3. stage sends at most 1.1 times what place sends, and writes at most 1.3 times as much; hand writes more rows than stage.
4. Ready within 1.3 times the time of place, `check` left out (it reads all that is staged).
5. After a kill the second run sends under 0.7 of a whole one.
6. After gc and repack the stores of place and stage are within 2%.
