# Exact native SQLite verified direct page borrow: qualified, CPU decision held

All original normal, focused race, producer identity and zero-fuzz replay gates pass. Native exact standalone Git blob 45479c2cc4b1524b3a8da68d4e6b57a56776ad10, SHA256 e0c67c886de921b39d51561ffa6f933417599aad3b8deb33aea1098879b7eb9f. Both real SQLite3.55 source databases generated from 1,070 upstream verified original files, exact full decoder and selected original ranges, generic error/order/fault controls. Four paired normal CPU/allocated-byte medians:

| Page/shape | CPU ms stock → borrow | Alloc B stock → borrow |
|---|---:|---:|
|4096 cold|5.314→38.211|5,202,800→4,134,704|
|4096 warm|3.271→7.312|4,023,920→3,369,560|
|16384 cold|7.615→8.669|7,250,824→4,620,424|
|16384 warm|5.433→4.660|6,006,592→3,635,008|

Meaningful allocation saving across every lane. However 4KiB normal CPU direction is adverse and unstable (one 712ms warm candidate arm versus nearby 2–3ms). Hold CPU admission pending extended 2060 same exact source with 12 alternating pairs per lane and 512 verified ranges; not an accepted patch at this checkpoint.
