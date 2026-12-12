# MA1994: actual backend demand behind signed logical ranges

The probe records the operands of the existing backend read,
without changing whether they use its page cache. Used exact
signed logical range responses against ordinary offloaded bodies
and a source-derived pinned zstd cohort. Every request checked
the source bytes. The hook also counts whether smaller operands
share a page with another operand in the same request.

| 48-request lane | Backend calls | Cached below 16 KiB | Isolated cached below 16 KiB |
| --- | ---: | ---: | ---: |
| Ordinary isolated 4 KiB | 50 | 17 | 13 |
| Ordinary isolated 64 KiB | 76 | 9 | 1 |
| Ordinary mixed 4 KiB | 19 | 8 | 6 |
| zstd isolated 4 KiB | 15 | 5 | 3 |
| zstd isolated 64 KiB | 26 | 3 | 0 |
| zstd mixed 4 KiB | 4 | 0 | 0 |

The full table includes actual backend GET and wire counts.
A 4 KiB response is usually not a 4 KiB body operand. This
substantially limits extrapolation from MA1993. Same-page
within-request reuse is also not captured by a first-touch size
heuristic alone.

Reproduction: in the pinned DF79 package apply generate.py to
zeros3.go, add this test plus the LR629 and LR631 test helpers,
export LR631_CORPUS with the pinned source archives, and run
go test -short -v -run '^TestMA1994SignedReadDemandGeometry$' -count=1 .
