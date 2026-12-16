from pathlib import Path
import sys
p,q=map(Path,sys.argv[1:])
s=p.read_text()
def ins(old,new):
    global s
    assert s.count(old)==1,old
    s=s.replace(old,new)
ins('marker fingerprint previous tmp rc','marker fingerprint previous tmp rc pending pf ph leaf');
ins('    # Each failed/interrupted attempt remains inspectable;',
'''    pending="$marker.pending"
    if [[ ( "$name" == focus || "$name" == race ) && -f "$pending" && ! -L "$pending" ]] && IFS=$'\t' read -r pf ph leaf <"$pending"; then
        local prefix="${log##*/}.$name.attempt." recovered candidate digest
        candidate="${log%/*}/$leaf"
        if [[ "$log" != */* ]]; then candidate="$leaf"; fi
        if [[ "$pf" == "$fingerprint" && "$ph" =~ ^[0-9a-f]{64}$
           && "$leaf" == "$prefix"* && "${leaf#"$prefix"}" =~ ^[A-Za-z0-9]{6}$ ]];then
            for recovered in "$log" "$candidate";do
                if [[ ! -f "$recovered" || -L "$recovered" ]];then continue;fi
                digest=$(sha256sum -- "$recovered") || return
                if [[ "${digest%% *}" != "$ph" ]] || audit_missing_runtime_tests "$name" "$recovered";then continue;fi
                if [[ "$recovered" != "$log" ]];then mv -- "$recovered" "$log" || return;fi
                tmp=$(mktemp -- "$marker.XXXXXX") || return
                printf '%s %s\\n' "$fingerprint" "$ph" >"$tmp" || return
                mv -- "$tmp" "$marker" || return
                rm -f -- "$pending"
                printf 'recover %s [%s]\\n' "$name" "${fingerprint:0:12}" >&2
                return 0
            done
        fi
    fi
    # Each failed/interrupted attempt remains inspectable;''')
ins('''        mv -- "$tmp" "$log" || return
        previous=$(sha256sum -- "$log") || return
        tmp=$(mktemp -- "$marker.XXXXXX") || return
        printf '%s %s\\n' "$fingerprint" "${previous%% *}" >"$tmp" || return
        mv -- "$tmp" "$marker" || return''',
'''        if [[ "$name" != focus && "$name" != race ]]; then
            # Do not promote an artifact phase without its own artifact proof.
            mv -- "$tmp" "$log" || return
            previous=$(sha256sum -- "$log") || return
            tmp=$(mktemp -- "$marker.XXXXXX") || return
            printf '%s %s\\n' "$fingerprint" "${previous%% *}" >"$tmp" || return
            mv -- "$tmp" "$marker"
            return
        fi
        previous=$(sha256sum -- "$tmp") || return
        local proof
        proof=$(mktemp -- "$pending.XXXXXX") || return
        printf '%s\\t%s\\t%s\\n' "$fingerprint" "${previous%% *}" "${tmp##*/}" >"$proof" || return
        mv -- "$proof" "$pending" || return
        mv -- "$tmp" "$log" || return
        tmp=$(mktemp -- "$marker.XXXXXX") || return
        printf '%s %s\\n' "$fingerprint" "${previous%% *}" >"$tmp" || return
        mv -- "$tmp" "$marker" || return
        rm -f -- "$pending"''')
q.write_text(s)
