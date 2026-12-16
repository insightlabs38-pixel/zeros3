# MA4284: eliminate full-page copies for clipped header/payload crossings

MA4270 avoids concatenation on contained ranges but leaves one-byte
crossings allocating the full opaque page. Construct the requested
slice only for a non-whole, positive crossing that selects at most
256 KiB. Continue to write once per segment; splitting writes would
change sink error behavior. Verify payload first even if the request
needs only header bytes. Whole pages, malformed geometry and zero
length keep the stock path.

Combine on the pristine owner with the narrow MA4270 guard only once.
Direct and signed actual DuckDB mixed-list plus Arrow nested panels;
extra 4 KiB, 128 KiB, above-cutoff and full-page controls. Same
source identity/order/bytes and write shape, exact output/error,
normal/race, both Linux builds and exact forward/inverse. Treat this
as reconstruction allocation reduction, not a basis-I/O change.
