# DF167: packs that change tier send, read and prove each byte once

Baseline research/next 0ab0dc7f (DF160-DF163, engine 24ce0cc2). Integrator of DF164-DF167 (integration and gates: last sections). MB = 10^6 bytes.
Host: 4 vCPU, 15 GiB, ext4, Go 1.27.5; the remote is a ZeroS3 process behind a relay that models the link. "Atlas" X2/E1/F1 is in no branch; DF22, 23, 55, 80, 117-120, 141, 142, 156-159, dot's
MA1524-1582 and the current source were used, and the S3 multipart documentation.

## Cost map of the pin
- **Offload was serial**: one object is sent, asked for, read back, probed per pack and fenced before the next begins. 77 MB took 7.3 s on 1 Gbit/s and 20 ms, 0.65 s of it wire time.
- **Finished steps were forgotten.** A pack sent before a cut, recalled for work, or still held for a backup was sent again; a bundle under another name, so stored twice. A broken
  multipart upload began at part 1, a broken read-back at byte 0 (an object that needs over 60 s never finished one).
- **Recall proved a pack by decoding every record**, after writing it, although the pack's id is a digest of its bytes; it began anew after a cut and ignored cached pages.

## What was built (zeros3.go 13g, "the staged handoff")
1. **Four objects under way**, one bound on upload buffers for all (64 MiB as before). Only the caller publishes; one fence read, sent after the read-backs, covers all that are ready.
2. **The remote is the journal.** Objects are named by content: an offload asks first (the HEAD it used to send afterwards) and reads back what it finds. Found or sent, the
   proof is the same: every byte read back, SHA-256 against the local pack, which is proven by its id. Recalled members return to their old bundle while no pack of it is lost.
3. **Uploads go on** with parts whose size and MD5 the endpoint lists; **read-backs go on** where they stopped, also those of backups. A request body's deadline grows with its size.
4. **Recall** proves the id while the bytes arrive, takes cached pages, and keeps its staged part when the link breaks. A torn stage or a bad page costs one more attempt.

No format, feature, flag, file kind or eligibility rule changed. New report fields: `reused_objects`, `reused_object_bytes`, `resumed_upload_bytes`.

## Results (held out: code/HOLDOUT.md; Django and SciPy releases; three rounds, two for SciPy large; medians, new / pin; all rows, 50 ms too, in raw/holdout.md)

| 20 ms, 1 Gbit/s | offload ms | offload after recall: ms, MB up | recall: ms, CPU | after a cut: offload ms, MB up |
|---|---|---|---|---|
| Django, small packs (20 MB) | **798** / 2580 | **456** / 2517, 0 / 20.3 | 0.96, 0.90 | 536 / 1385, 7.8 / 10.8 |
| SciPy, small packs (64 MB) | **1879** / 7030 | **1058** / 6996, 0 / 63.5 | 0.98, 0.88 | 1012 / 3747, 24.4 / 35.6 |
| SciPy, large packs (172 MB) | **4660** / 17629 | **2681** / 17116, 0 / 172 | 0.95, 0.91 | 2502 / 8449, 93.5 / 95.6 |
| Django, coded history, one pack | 841 / 838 | 472 / 819, 0 / 7.2 | **0.66, 0.21** | 502 / 819, 0 / 7.2 |
| SciPy, coded history, three packs | 1597 / 2867 | 796 / 2750, 0 / 28.8 | **0.76, 0.27** | 1581 / 1666, 16.8 / 17.0 |

- At 50 ms, 200 Mbit/s: offload 0.33-0.57 for more than one pack, after a recall 0.21-0.59. The pin against itself: within 3% outside the cut runs. CPU of an offload 0.76-0.99.
- Beside an online offload, random 4 KiB reads keep their p99 at 1 Gbit/s (26-28 against 26 ms); on a full 200 Mbit/s link it goes from 57 to 63 ms, for half as long (raw/foreground.txt).
  Eight objects at once gained little more on that link and cost 66 ms.
- **Modeled, not measured:** a returning pack saves its PUT; the read-back stays, which is most of the price where retrieval is billed.

**Expectations.** Met: 1, 3, and 4 in CPU. **Missed:** 2 for a single pack (0.58-0.61 of the time, bound 0.45). 5: a recall after a cut fetched less only in SciPy; windows of 4 MiB that broke were
thrown away. They are kept now, and all shapes fetch less (post hoc, raw/combined.md: 10.5 / 14.9, 3.6 / 7.1, 32 / 40, 15 / 26 MB). 6: CPU of a cut or rerun offload up to 1.19 times the pin's.
**Worse:** a cut leaves more objects half done (4 instead of 1), so less is offloaded at that moment (4.7 against 9.5 MB) and up to 18% more is sent in both runs together. Django's large shape had nothing to move:
packs that hold live manifests stay local.

## Limits
- One host, a modeled link, no provider, TLS or loss; crash cases are cuts at hooks. A single object gains nothing on its first way out.
- A recalled pack's object lasts as long as collection leaves it (15 minutes on a managed store without a backup of it). Bundles return whole or not at all.
- In an unmanaged repository a clean failure still aborts its upload, since nothing there would collect it. Only the first page of open uploads is looked at.
- Tests: raw/tests.txt. Planted defects: raw/defects.txt (12 of 13 caught, the other changes nothing).

## Integration of DF164, DF165 and DF166
All three were READY on the common pin with released leases; merged heads 544fcecc, aa507488 and 94328dcf. Each keeps its own report; nothing was dropped. No format, feature, section number or route was taken by the group.
- **DF165 and the staged offload** met in the function that DF167 replaced: a published object now carries its cached heat from the local bytes, and a recall reads through the new cache without counting
  as use and remembers what was cached for the object the pack may leave in again.
- **DF166's collection without a listing** looks at retired sidecars only. A pack that returned to its object has both a retired and a live one: the live one wins, tested with and without audit.
- **DF164's plans** (text conflict in ARCHITECTURE only) work over reused objects and backups unchanged.
- One fixture of DF165 depended on load and was made firm (raw/tests.txt).

`zeros3_df167_group_test.go`: a history of deltas is offloaded and read in ranges, again after a restart from the disk cache; a backup is made; everything is recalled, protected by local sets, one pack damaged and healed;
collections spare the backup's objects; the packs return to them without a PUT and nothing is stored twice; an archive read through the remote and the backup, restored as reader and as local store, give every byte.
raw/combined.md: the results above hold on the combined engine.

## Gates (raw/gate.txt)
Commit 5eca37281, engine ca04c184; the commit after it holds only this report. Each gate was started once, one after the other.
- `scripts/validate.sh fast`: exit 0, 249 s; 2827 selected, 2535 pass, 292 skip, 0 failing.
- **`scripts/validate.sh authority`: exit 0, 994 s**; 3152 selected, 2870 pass, 282 skip, and natively 125 selected, 114 pass, 11 skip; 0 failing, 0 unexpected skips. A clean run.
- Known and outside both: `TestDF80Readahead/random` fails natively here and on the pin (raw/tests.txt).
- Measured costs of the group's 35 new names were added, nothing else changed there: 305 of 3277 (9.3%) have none; the limit is 10%.
- Not run: race lanes beyond the named tests, root-qualify, qualify.

