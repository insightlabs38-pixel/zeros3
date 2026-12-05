# ZeroS3 Dot research state

- MA54 ACTIVE, owner `f3198388fbc0f28e930bffdc596ef4c8`, lease through 2026-12-05T10:36:10Z; closed DF39 pin.
- Five independent exact native candidates qualified on cloned inputs. Duplicate scope: dense build 78.12 to 26.79 ms, dense prune-refresh 112.49 to 24.54 ms. Standalone binary suffix conversion 9.79 to 6.78 ms at 16,384 validated frames, no new format.
- Materialized sorted merge 48.27 to 26.05 ms at 256,000 postings but added 4.1 MB allocation. Next exact streaming merge with no second posting array, then native recheck and selected/composed qualification.
