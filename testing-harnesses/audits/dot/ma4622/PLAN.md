# MA4622: exact root-manifest wire capacity and read-bound symmetry
The root encoder guesses header capacity and the decoder already
enforces a 1 GiB wire bound. Compute the exact fixed/header/entry
length before reserve, reject a count that cannot fit using a
division first, and compare the entire SHA-sealed output to stock.
Test exact size arithmetic at the existing limit without allocating
a limit-sized object. No wire/layout or decoder limit change.
