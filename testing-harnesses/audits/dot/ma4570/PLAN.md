# MA4570: authenticate a parity-recovered remote block using its existing proof
A raw remote-span read index is already authenticated and binds each
short output block. Test using that output certificate to accept a
temporary reconstruction from sliced ZSPAR1 helpers, without trusting
or publishing partial parity. Use a real pack, actual encoded parity
and authenticated index bytes; isolate one missing member and demand
several exact native proof blocks. Require a failed proof if helper
bytes do not reconstruct the recorded target. No persistent repair,
WAN claim, independent store test or on-disk format change.
