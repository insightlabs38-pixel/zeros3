# MA3092 · Publication descriptor reservation

Counting prepared segment descriptors before allocating their private
roster, including one final unit slot, matched all 3,072 descriptor
fixtures. At 32×2 records, it used 4,864 rather than 14,080 B/op;
at 256×4, 73,728 rather than 219,520 B/op. Reserving only the final
slot did not solve growth during collection. These are isolated Go
descriptor measurements, not publisher throughput. See MA3096 for
the real transaction qualification.
