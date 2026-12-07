#!/bin/bash
# Self-serve edit lock for a source file that more than one worker may need (a
# shared file outside every worker's territory). Workers take and return the
# lock themselves; no message to the supervisor is involved.
#
#   bash tools/filelock.sh claim   <file> <worker>   exit 0 = yours (also when you already hold it), 1 = held by another
#   bash tools/filelock.sh release <file> <worker>   exit 0 = released (or was not held), 1 = held by another
#   bash tools/filelock.sh list                      one line per held lock: file, holder, age in minutes
#
# Protocol: claim -> edit -> build gate -> commit -> release, in one stretch of
# work. A worker that gets exit 1 works on something else and claims again
# later; it does not wait in a loop and does not report the wait.
# A lock older than ANTHILL_LOCK_STALE_MIN minutes (default 30) is stale (its
# holder stopped without releasing): claim takes it over and says so.
# Locks live in .anthill/locks/ (created on the first claim with a .gitignore
# that keeps them out of git), one directory per file; mkdir makes the claim
# atomic. <file> is a path relative to the project root, or an
# absolute path inside it.
root=$(cd "$(dirname "$0")/.." && pwd) || exit 3
cd "$root" || exit 3
STALE_MIN=${ANTHILL_LOCK_STALE_MIN:-30}
dir=.anthill/locks
key() {
  local p=$1
  if command -v cygpath >/dev/null 2>&1; then case "$p" in [A-Za-z]:[\\/]*) p=$(cygpath -u "$p");; esac; fi
  p=${p//\\//}; p=${p#"$root"/}; p=${p#./}
  echo "${p//\//__}"
}
age_min() { echo $(( ( $(date +%s) - $(stat -c %Y "$1") ) / 60 )); }
case "$1" in
  claim)
    [ -n "$2" ] && [ -n "$3" ] || { echo "usage: filelock.sh claim <file> <worker>" >&2; exit 3; }
    mkdir -p $dir; [ -f $dir/.gitignore ] || printf '*
!.gitignore
' > $dir/.gitignore
    l=$dir/$(key "$2")
    if mkdir "$l" 2>/dev/null; then echo "$3" > "$l/holder"; echo "claimed: $2 by $3"; exit 0; fi
    h=$(cat "$l/holder" 2>/dev/null)
    if [ "$h" = "$3" ]; then touch "$l"; echo "claimed: $2 by $3 (already yours)"; exit 0; fi
    a=$(age_min "$l")
    if [ "$a" -ge "$STALE_MIN" ]; then echo "$3" > "$l/holder"; touch "$l"; echo "claimed: $2 by $3 (took over a stale lock of ${h:-unknown}, $a min old)"; exit 0; fi
    echo "held: $2 by ${h:-unknown} for $a min"; exit 1;;
  release)
    [ -n "$2" ] && [ -n "$3" ] || { echo "usage: filelock.sh release <file> <worker>" >&2; exit 3; }
    l=$dir/$(key "$2")
    [ -d "$l" ] || { echo "released: $2 (was not held)"; exit 0; }
    h=$(cat "$l/holder" 2>/dev/null)
    [ "$h" = "$3" ] || { echo "held: $2 by ${h:-unknown}, not released"; exit 1; }
    rm -rf "$l"; echo "released: $2"; exit 0;;
  list)
    for l in $dir/*/; do [ -d "$l" ] || continue; n=$(basename "$l"); echo "${n//__//}  $(cat "$l/holder" 2>/dev/null)  $(age_min "$l") min"; done; exit 0;;
  *) sed -n 2,18p "$0" >&2; exit 3;;
esac
