# MA3802: native oversized initial remote prefetch attribution
LR940 found an admission cliff: a merged span over half the cache cannot
reserve any pages, even when the budget is fully free. Test the narrower
runtime variants of clipping only an individually unreservable span to
the existing full or quarter admission cap. Keep existing sort, default
path, covers-pages math, reservations, HTTP client, fill and close.
Price cached signed-origin client work, actual GET/wire counts and exact
reads for wide demand, sparse late demand, short demand after oversized
lookahead, and ordinary below-cap demand. The controlled loopback origin
does not authenticate sigv4 or demonstrate external network performance.
Do not qualify a default change from this cut, even if one lane wins.
