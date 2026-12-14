# MA3226: Post-durability expiry acknowledgment cuts

J1 can already have durable abort frames when its separate
acknowledgment watermark fails. Exercise failed advance and failed
advance plus removal, then prove replayed identity versus reported
count and poison on the later group. The initial J2 watermark idea
was inapplicable: owner source uses sealed J2 framing with no J1
watermark. For J2 capture a disposable copy after journal sync but
before replacing the visible roster, and prove exact durable replay.
No change to the journal or production patch.
