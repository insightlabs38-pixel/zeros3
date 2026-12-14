# MA3102 · Reserve only the bulk DELETE XML response buffer

MA3091 found that one size hint saved 9–29% of cumulative allocation
across regular large replies. Presizing result rows saved much less.
Qualify only the renderer's hint for at least 32 returned rows, not
the request planner. Preserve escaping, append ownership, one write,
quiet behavior, ordering and every status. Check both sides of the
guard and a high-escaping control using encoding/xml and signed HTTP,
plus existing DELETE history, body checks and race.
