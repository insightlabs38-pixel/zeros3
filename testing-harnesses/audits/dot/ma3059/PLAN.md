# MA3059 · Whole-frame holdout for the combined dictionary-index changes

MA3054's independent builder tests cut repeated/mixed CPU and avoided a
2 MiB filter on gram-free inputs. Test both changes together in the real
frame encoder, not just its builder. Use a new release holdout, exact
outputs and exact dictionary choices, and no-literal/short-literal
controls. Require CPU gains or lower allocation without a repeatable
regression beyond A/A. Exclude the writer reset from MA3052 so the
effects remain separable.
