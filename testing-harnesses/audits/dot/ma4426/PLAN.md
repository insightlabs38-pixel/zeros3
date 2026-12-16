# MA4426: pack-order reuse over actual pack generations
Signed fixture producing 24 independently sealed stored packs, then an append,
then actual physical hot-to-cold move and reopen. Compare exact control and
projection order with changing T0 membership and competing candidates. No
maintenance action is driven by the trial order. Verify all signed stored
payloads before considering a clean integration tied to placeCache lifetime.
