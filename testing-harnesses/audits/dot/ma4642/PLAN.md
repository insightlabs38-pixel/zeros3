# MA4642: qualify exact binary root capacity as an independent patch

Carry the measured MA4622 reserve sizing and existing reader limit into
the typed binary root encoder only. Check signed protection-set reads,
backup capture, registry validation and release crash paths under
ordinary/race, one stamp, both Linux builds and exact inverse. Do not
change JSON registry encoding, decoder, output bytes, or admission limits
on any other producer.
