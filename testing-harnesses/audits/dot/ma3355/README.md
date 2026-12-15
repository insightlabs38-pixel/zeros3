# MA3355: validate without materializing protected rows

Ordinary and race checked 1,885 on-disk row mutations and
truncations against the incumbent decoder (1,261 valid);
accepted counts and failures matched. Legacy time encoding,
inline string dictionaries and inline/canonical identities
also passed. The prototype did not skip the structural scan.
Errors use the incumbent decoder/result rather than a new
error policy. The live generation swap left the old view
unchanged.

[MA3354](../ma3354/README.md) shows the result, including the
guard-only and ordered-only controls. No journal or persistent
format change.
