# MA3696: price sparse Zstd head routing by actual table bytes

MA3678's conservative window/32 guard never triggered on
either authentic 4 KiB wheel-content trace. The denominator
also counts a full plaintext block (typically 128 KiB), so
a 2 MiB window can miss even with no prior-block reach.
Keep full hash width and the 32-probe dense fallback. Price
an alternative guard on actual power-of-two allocation: only
route if its sparse head is at most half the original dense
head. Repeat the authentic traces and count real routes and
promotions. No default wins without exercised independent
ranged results and no material regression.
