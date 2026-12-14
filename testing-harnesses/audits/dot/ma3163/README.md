# MA3163 · Full-rate allocation profile of a real authority delta

The corrected profile matched both 26,040,320-byte curl materializations
after reopen, with an empty interval reading zero allocations. Each
whole read allocated about 94.87 MB. The output slice was 26.04 MB;
61–63 MB of additional allocation was associated with the packed
record reader on worker stacks (62.13 MB and 62.40 MB in the two runs).
Total attribution matched the independent Go counter within 2 KB.

The harness now sums runtime rows by stack before differencing:
Go tracks allocation size too, so equal stack labels are not unique.
A separate minimal size-class control confirms exactly 786,432 bytes
for two allocation sizes on one stack without repeating either full profile. These are
cumulative allocations, not retained heap, disk I/O, or timing.
MA3176 separates actual codec and repeated-read occurrence before any
reader or buffer change.
