# 501: fused scalar fold (exact; held for mixed whole-pack performance)

Unit501 exact pure-Go fused scalar word parity fold reference, current DF151. All actual native pack data/parity bytes and mathematical verified scratch reconstruction match. Kernel median speedups parity1 1.074x (10/16 wins), parity2 1.353x (16/16), parity3 1.303x (15/16). Full native pack encoder across four families x 16/64KiB slice widths: m2 median 0.905x (3/8 wins), m4 0.979x (3/8 wins), range 0.684–1.973x; reconstruction control (unchanged arithmetic) also varies m2 .937x, m4 .970x. Kernel-only gain does not reliably transfer to whole pack; HELD, no production promotion. Full reference patch, source, receipts and paired medians preserved. 128 qualified/81 published.

Native pack baseline owner DF151 41fabe8c60e7769a411d3dde0321347790e42840. No format or production patch.
