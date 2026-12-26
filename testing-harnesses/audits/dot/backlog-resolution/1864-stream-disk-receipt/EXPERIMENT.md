# 1864: bounded streaming native pending disk receipt

Independent original DF211; reference 1848 verified actual pending 4,096/16,384/65,536 edit vectors. At 65,536 exact receipt bytes 2,980,859, median native 27.65 ms/19.78 MB vs reference 7.57 ms/36 KB. Native small completed receipt stays original. For >=1024 edits stream exact current JSON field order/omissions into 32 KiB buffered checksum and same file creation/sync/close/rename/dir-sync envelope; no wire/reader or checkout recovery proof change, no artificial edit limit.

Compare exact extracted stock receipt writer for small/threshold cases (optional fields, escaped text) and actual native 4K/16K/65K fragmented native checkout receipts. Exact byte checksum/parse, durable stream, resume and all small native data+zero bytes plus deep verification. Preserve errors and complete publication. Producer guard and independent replay qualification; no stack with other checkout patches.
