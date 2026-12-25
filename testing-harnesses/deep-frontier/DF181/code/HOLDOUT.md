# DF181 held-out plan (written before any of this data was fetched; the engine is the commit that adds this file, or a later one whose change the README names)

Development: Go 1.25.1-1.25.3 (`src/cmd` as documents), golang.org/x/tools on an ext4 image, golang.org/x/net as a tree; `replica.py ... dev`, `faults.py ... dev`.
Held out (SET `held`): cilium v1.18.0-3 as documents, prometheus v0.304-0.307 on the image, istio v1.27.0-3 as a tree; four captures. If a version is
not served, the next one of the same minor line is taken and named.

`replica.py`: 3 rounds, the arms rotated, both ways of writing documents (`changed`: only files that differ; `all`: every file again). `faults.py`: seeds 11 and 12.

Expected, states 2-4, sums over states, medians of rounds:
1. Metadata on both legs, new against pin: at most 5% where only changed documents are written, at most 20% where all are.
2. Content sent: equal. Requests: `new` no more than the pin, `proven` at most 10 more for each capture.
3. First state: the replica allocates at least 10% less than the pin's, in less than 1% of its files, and the update takes at most 0.75 of the pin's time.
4. Time without the relay: `new` at most 1.1 of the pin where only changes are written, at most 1.3 where all is written.
5. `proven` reads back at most 1.15 of the content sent plus the manifests of the state, and costs at most 1.35 of `new` in time; reading everything while the server runs takes at
   most 0.5 of the pin's `capture verify` with the store stopped.
6. Every damaged chunk that the newest capture needs is counted, all are mended, and every restore from every arm is equal, with both engines.

Changed before the first run: istio v1.27 is not served by the module proxy (404); k8s.io/client-go v0.34.0-3 takes its place as the tree.
