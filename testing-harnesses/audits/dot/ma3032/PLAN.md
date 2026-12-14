# MA3032 · Don't format a chunk diagnostic on successful reads

Full and delta bundle parsers format a hexadecimal digest for
every payload before the read, although it is only printed
on truncation. Format it lazily if the same reader returns
EOF or unexpected EOF. Keep non-EOF errors, hash coverage,
record bounds, parser error precedence, and staged publication
unchanged. Measure shared and mostly-unique native bundles;
verify exact full/delta reports and local I/O error strings.
