# MA1993: exact first-touch reads versus 16 KiB remote cache pages

Six paired rotations of valid signed backend ranges into one
ordinary offloaded pack. Verified the whole object against its
recorded SHA-256 and checked the exact bytes of every 4 KiB
response. Three choices: stock page cache, always exact,
and an exact first touch before using a stock page on reuse.

| Request lane | Stock GETs / wire bytes | Exact GETs / wire bytes | First-touch GETs / wire bytes |
| --- | ---: | ---: | ---: |
| One-off pages | 48 / 786,432 | 48 / 196,608 | 48 / 196,608 |
| Sequential subpages | 24 / 393,216 | 96 / 393,216 | 48 / 491,520 |
| Recurring | 6 / 98,304 | 48 / 196,608 | 12 / 122,880 |
| Mixed | 46 / 753,664 | 80 / 327,680 | 52 / 286,720 |

The first-touch rule substantially reduces wire bytes on
one-offs and mixed access, but doubles GETs on sequential
subpages and recurrences. It is not a default recommendation.
These are lower-level backend calls, not public logical-object
range GETs. Next inspect the actual operand widths under public
signed reads, where one 4 KiB logical response may need an
entire stored record or codec input.

Reproduce on the pinned DF79 package with ma1993_test.go:
go test -short -v -run '^TestMA1993RemoteFirstTouchReadPolicy$' -count=1 .
