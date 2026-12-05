# LR26: first-build geometry is not the steady locator budget

**Verdict: separate initial run construction from the long-lived residency cap.** The same index can be built cheaply in larger groups, then reopened under a much smaller cap without rewriting sidecars. This is verified on the native engine, not a proposed runtime default. Keeping runs trades more durable bytes and colder positive lookups for much less resident locator metadata and a quicker repeat open.

### Same 131,072 primary digests, 147,328 physical locations

Median of three rotated fresh-store repeats; file bytes are locator sidecars only. First build is distinct from a matching repeat reopen.

| Residency limit | Initial run births | First build wrote | Reopened run bytes | Accounted resident locator metadata on reopen | CPU first / repeat open |
| ---: | ---: | ---: | ---: | ---: | ---: |
| 0 (all resident in this control) | 0 | 0 | 0 | 8.00 MB | 71.5 / 46.3 ms |
| 512 | 128 | 26.07 MB | 8.69 MB | 0.451 MB | 341.5 / 3.10 ms |
| 2,048 | 128 | 26.07 MB | 8.69 MB | 0.451 MB | 354.5 / 3.49 ms |
| 8,192 | 19 | 16.19 MB | 8.63 MB | 0.396 MB | 119.0 / 2.55 ms |
| 32,768 | 5 | 8.64 MB | 8.64 MB | 0.402 MB | 66.5 / 5.74 ms |

At 512 and 2,048 the first builder can't group two full source pack indexes; both repeatedly merge the same initial geometry. **Building at 32,768 and reopening at 512 preserved all five runs with zero new sidecar writes** in all three trials. It wrote 67% less than building at 512. Sampled median first-build RSS rise was 9.97 MB versus 28.23 MB despite the higher build cap (distinct RSS panel, not an absolute upper bound). The 8,192 → 512 transition also preserved its layout. This does not prove later live spill/merge behavior will preserve five runs indefinitely.

### What changes under ongoing churn and colder reads

- **Archive churn:** at cap 512, ingest wrote 1.68 MB of locator metadata (25 spills, three merges); 2,048 wrote 0.52 MB (six spills, no merges); 8,192 wrote 0.47 MB (one spill), but incurred 0.56 MB of later purge writes versus 0.026 MB at 2,048. Those are separate owner-process windows, not total device writes. No universal winner. A 2 MiB instead of 1 MiB source-segment target at cap 512 wrote 0.90 MB in the ingest window, but sometimes remained above the resident record threshold. Do not treat that knob as a strict RAM cap.
- **Read mix matters:** cache-disabled warm uniform batches of 768 probes took 0.24–0.37 ms on disk layouts vs 0.027 ms all resident. Hinted-cold disk batches took 77–89 ms and read ~2.14–2.21 MB physically. This is the locator lookup, not a full signed request. Warm 4 MiB application-cache repetition avoided point row reads; in isolated hinted-cold samples, sorting the same mixed requests reduced wall time but read ~3× more device bytes. All-miss point samples made zero physical row reads; older-hit samples traversed more physical locations than recent hits.
- **Reader optimization isn't placement:** at the matched 8,192 native after-prune stage (one 8,044-row run plus 2,524 resident locations), MA36 reduced complete-scan allocation 777,648 → 262,816 bytes and median CPU 2.67 → 1.23 ms, without changing the sidecar geometry. The separate cap-512 stock/MA36 runs settled to five vs three runs, so their CPU difference is not a clean attribution.

Qualification: stock DF38 7a97e801e273c9a56317590a25b14cfd5549bb70, 37 passing acquisitions/controls, 750 signed whole/range checks, deep verification of the native churn cells and snapshot preservation. Six primary full papers; no new engine patch or default. Next: test a bounded initial-builder grouping target independent of the steady cap, with exact identity and comparable ingest/reopen checks.

[Methods and papers](LITERATURE.md) · [Cost model](DESIGN.md) · [Freeze](FREEZE.md) · [Reproduce](REPRODUCE.md) · [Raw runs](raw/)
