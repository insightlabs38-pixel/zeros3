# MA4652: qualify bounded trailer ownership for genuine bundles only

Carry the MA4612 ring into the existing full-hash verifier only when
bundle trailer bytes are needed. Keep the existing ordinary pack
path for isolation. Independently exercise same-byte retry from
the signed backup fixture and a signed prepared bundle whose footer
and trailer wrap the 1 MiB resident boundary. Retain exact tuple
checking, old parser error ordering, both Linux builds and inverse.
