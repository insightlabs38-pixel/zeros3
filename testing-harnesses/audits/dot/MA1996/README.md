# MA1996: signed-object first-touch bypass is not selected

Replayed the MA1994 signed logical range responses in three
rotating orders: stock, exact first touch for eligible within-page
operands up to 8 KiB, and the same up to 12 KiB. Every response
matched the true object bytes. The remote disk cache stayed disabled
to expose backend wire costs. The isolated lanes invalidated
backend pages but used the stock precise serving purge, so upper
serving caches could persist. This is a test-only policy hook.

| Cold 4 KiB logical reads | Stock GETs / wire bytes | 8 KiB cutoff | 12 KiB cutoff |
| --- | ---: | ---: | ---: |
| Ordinary | 48 / 786,432 | 52 / 808,578 | 55 / 840,267 |
| zstd releases | 14 / 229,376 | 16 / 241,642 | 16 / 241,642 |

Wider and warm/mixed controls also did not save requests or
wire bytes. Fixed terminal response size is not enough information:
these requests depend on other nearby pack bytes, and the stock
page fetch already serves a later operand. Preserve stock cache
behavior. Reproduction: pinned DF79 package, generate.py and
this test plus the LR629 and LR631 helpers, then run
go test -short -v -run '^TestMA1996SignedFirstTouchAlternatives$' -count=1 .
