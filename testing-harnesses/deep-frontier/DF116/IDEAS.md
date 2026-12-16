# DF116 ideas (beyond scope)

- Scheduled optimize slices are scoped by key directory (optScopeOf), and out-of-scope objects are not bases, so a
  checkpoint series stored one directory per step (step140000/model.safetensors) forms layout-family containers only
  in whole-store passes (the scheduler's first pass, `zeros3 optimize`, offline maintenance). Grouping scheduler
  families by content (the layout signature zn7FamilyNear computes) would change foreground scheduling, which this
  batch was not to redesign.
