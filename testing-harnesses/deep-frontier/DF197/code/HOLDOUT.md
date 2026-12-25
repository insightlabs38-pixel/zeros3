# DF197 held-out plan (written before any of this data was fetched; engine frozen at the commit that adds this file)

Development used the Go 1.27.5 source tree, synthetic files and this machine's own `/usr` (to see which attributes exist). `code/holdout.py` runs everything.

Data, states in order:
- **small**: PyPI wheel `ansible` 11.1.0, 11.2.0, 11.3.0, 11.4.0, 11.5.0, unpacked, each over the one before (files that are equal keep their times, as an installer that
  compares would leave them).
- **large**: PyPI wheel `opencv-python-headless` 4.10.0.84, 4.11.0.86, 4.12.0.88, the same way: few large binaries (adverse: little to save, hashing dominates).
- **system**: `debootstrap --variant=minbase` of Ubuntu noble, then with `iputils-ping,acl,systemd` included: owners, set-id bits, devices, capabilities. One change of mine: an ACL, a user
  attribute and a FIFO on top, since a fresh system may have none.

Arms, each with a new server, store and caches per round; every client talks through `relay` (DF178), which counts bytes:
- **tree** and **tree2** (A/A): `zeros3 tree import|sync -endpoint`, this engine.
- **restic** 0.20.0, `backup` into an S3 bucket of the same server: the usual tool for this job against the same storage.
- **objects**: the pin's `zeros3 sync DIR s3://...` and a snapshot: what the pin offers while it serves. It has no deletions, links, modes or times.
- **offline**: the pin's `tree sync -store`, with the server stopped: the same trees without a network. (system: `-skip-special`.)
- **rsync** 3.2.8 to a daemon, `-aHAX --numeric-ids --link-dest`: whole files, no server-side store.

Three interleaved rounds on loopback; one round of small and large at 100 Mbit/s (tree with `-wire-link-mbit 100`, rsync with `-z`). After the last state one more sync with nothing changed.
Then the last state is restored by tree, restic and (small, large) offline, and every tree generation is compared with a saved listing of its state: names, types, bytes, links, modes,
owners, times, devices, attributes. Stores are measured as left, and after the server's store had an offline `repack -apply`.

Expected (medians; "later" is the sum over the states after the first):
1. Every tree generation equals its state in everything listed. The pin's offline tree of `system` does not.
2. later, loopback: tree wall at most 0.7 of restic's and at most 1.5 of offline's.
3. later: tree bytes on the wire at most 1.0 of restic's; client CPU at most 0.6.
4. At 100 Mbit/s, later: tree wall at most 0.8 of restic's.
5. Nothing changed: tree wall at most 1.5 of rsync's and at most 0.5 of restic's.
6. Store after repack: tree at most 1.0 of restic's.
7. first state: tree wall at most 1.0 of restic's (no claim against rsync, which stores plain files).
