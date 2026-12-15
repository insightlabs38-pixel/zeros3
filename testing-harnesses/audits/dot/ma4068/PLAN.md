# MA4068: attribute frame sizing wins and check split recoding

MA4054's sizing arm changed the final envelope and the residual-program
lane builder together. Compare these separately and combined before a
clean patch. A fourth independent arm presizes the ordinary shift-coded
recoder, avoiding incremental growth of the literal lane and using
the original program length as an inline capacity hint. Keep residual
search and hidden controls unchanged. Repeat the same planner fixtures
and original framed-wire tests, exact options and bytes, ordinary and race.
