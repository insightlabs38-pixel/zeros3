# DF169 held-out plan (written before any of this data was fetched or read; engine frozen at 1f3391c75)

Development used only synthetic 256- and 512-byte objects. Arms: pin d1a28c22c, pin again (A/A), new. Each arm has its own store; arms interleave.

| set | what | why |
|---|---|---|
| linux | release tarballs 6.12 then 6.13, every regular file an object, same keys | about 90k files a release, retention |
| icons | npm @mui/icons-material 6.1.0 then 6.2.0 | very many tiny files |
| git | distinct blobs, trees and commits of this repository up to 16 KiB | authentic identities, no paths |
| small | npm typescript 5.6.2 | control: must stay below the resident bound |
| scale | 1.5M synthetic objects of 200 B, new seed | past the pin's own bound (1 Mi records) |

Steps: put all (32 writers), close, allocated bytes; reopen in fresh processes, warm and with the page cache dropped; 20000 random GETs, each compared with the source;
put the first release again (all present); put the second release over the first, prune to one version, one online maintenance pass, close, allocated bytes, reopen, read everything back.

Expected of new against pin, for stores past 131072 records:
1. heap after open lower by at least 40 bytes a record beyond the bound; peak memory of the ingest no higher;
2. open: at most 0.8 of the wall time warm;
3. GET p50 at most 1.03 and p99 at most 1.10 of the pin; ingest CPU at most 1.03;
4. allocated bytes: at most 0.2% more below the pin's own bound (the pin has no run files there), at least 5% less on `scale`;
5. `small`: no run file, everything level within the A/A spread;
6. every object exact in every arm.

## Second set (written after set 1 was read, before this data was fetched)

Set 1 showed new above the pin in ingest CPU (`git` 1.08) and in peak memory of the re-put (`scale` 1.16). A spill looked every record up in its
pack's mapped index by binary search. Changed since: one sequential read of the index per pack, and scans read files instead of mappings.
`linux2`: release tarballs 6.6 then 6.7, files up to 16 KiB, three rounds. `scale` again, two rounds, put and re-put (same generator, so a confirmation only).
Expected: ingest CPU at most 1.03 and peak memory at most 1.05 of the pin; the other expectations as above. The open is timed six times a round.

## Final engine (written after set 2)

Set 2 left ingest CPU on `scale` at 1.10: spills rescanned levels of the open segment. After that change `git`, `linux2` and `scale` were run once more (raw/final.txt): data already seen, so a
confirmation of the final engine, not a holdout. A first attempt was thrown away without a look at its numbers: two copies of the runner had overlapped. The runner takes a lock now.
