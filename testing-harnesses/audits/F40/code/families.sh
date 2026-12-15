# families.sh: trace and script per family (sourced by run1.sh). DATA=/home/user/f40/data.
DATA=${DATA:-/home/user/f40/data}
END="frag:end,dissect:end,cold:200:end,reopen"
# loops MANIFEST SECONDS: ticks that cover the manifest's time span (frozen rule for held-out families).
loops() { awk -F'\t' -v t="$2" 'NR==1{a=$7} {b=$7} END{printf "%d", int((b-a)/t)+2}' "$1"; }
fam() {
  case $1 in
  h-requests|h-flask) MAN=$DATA/$1/manifest.tsv; KEEP=3; SCRIPT="loop:$(loops $MAN 604800):tick:168h;passN:2;prune:3;track,$END" ;;
  h-co2) MAN=$DATA/h-co2/manifest.tsv; KEEP=3; SCRIPT="loop:$(loops $MAN 86400):tick:24h;passN:2;prune:3;track,$END" ;;
  h-zipf) MAN=synth:zipf:4000:30000:7331:0.8:15; KEEP=2; SCRIPT="loop:40:tick:24h;passN:2;prune:2;track,snap,loop:50:tick:24h;passN:2;prune:2;track,delburst:4,loop:60:tick:24h;passN:2;prune:2;track,dropsnap,loop:150:tick:24h;passN:2;prune:2;track,$END" ;;
  d-express) MAN=$DATA/d-express/manifest.tsv; KEEP=3; SCRIPT="loop:906:tick:168h;passN:2;prune:3;track,$END" ;;
  d-nyt) MAN=$DATA/d-nyt/manifest.tsv; KEEP=3; SCRIPT="loop:1092:tick:24h;passN:2;prune:3;track,$END" ;;
  d-zipf) MAN=synth:zipf:3000:24000:4001:0.5:20; KEEP=2; SCRIPT="loop:60:tick:24h;passN:2;prune:2;track,snap,loop:60:tick:24h;passN:2;prune:2;track,delburst:5,loop:80:tick:24h;passN:2;prune:2;track,dropsnap,loop:140:tick:24h;passN:2;prune:2;track,$END" ;;
  c-*-on|c-*-off) # backlog cost map: same history with no maintenance, then one online convergence or one offline repack
    local b=${1#c-}; b=${b%-*}; if [ "${b#requests}" != "$b" ] || [ "${b#flask}" != "$b" ] || [ "${b#co2}" != "$b" ]; then fam h-$b; else fam d-$b; fi || return 1
    local m=conv; [ "${1##*-}" = off ] && m=offline
    SCRIPT="${SCRIPT//;passN:2/}"; SCRIPT="${SCRIPT%,$END},${END//:end/:pre},$m,track,$END" ;;
  *) echo "unknown family $1" >&2; return 1 ;;
  esac
}
