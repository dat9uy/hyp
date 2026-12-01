#!/bin/sh
# judge.sh [-o OUTDIR] BUILD EXAMPLE...
#
# Runs each example file on a fresh copy of the folder BUILD, and compares the
# output with the example's floors and ceilings, as the handoff's spec states.
# Prints one line per example: "met EXAMPLE", or "failed EXAMPLE: floor N",
# "failed EXAMPLE: ceiling N" or "failed EXAMPLE: form". With -o, it keeps
# each output as OUTDIR/EXAMPLE.out. Exit 0 when every example is met, 1 when
# one is not, 2 on bad arguments. It uses no Go and no git.
set -u
keep=
if [ "${1-}" = -o ]; then keep=$2; shift 2; fi
[ $# -ge 2 ] || { echo "usage: judge.sh [-o OUTDIR] BUILD EXAMPLE..." >&2; exit 2; }
[ -d "$1" ] || { echo "judge.sh: $1 is not a folder" >&2; exit 2; }
build=$(cd "$1" && pwd); shift

# has OUT TEXT: OUT holds the text of TEXT without its final newline.
has() {
  awk -v RS='\001' 'NR == FNR { o = $0; next } { f = $0; sub(/\n$/, "", f) }
    END { exit !(f != "" && index(o, f) > 0) }' "$1" "$2"
}

all=0
for ex in "$@"; do
  t=$(mktemp -d) || exit 3
  mkdir "$t/w" "$t/s"
  (cd "$build" && tar -cf - --exclude ./.git .) | (cd "$t/w" && tar -xf -)
  # Split the example: input files go into the copy, the other sections to $t/s.
  awk -v w="$t/w" -v s="$t/s" '
    /^-- .* --$/ {
      name = substr($0, 4, length($0) - 6)
      if (name ~ /^input\/[A-Za-z0-9._\/-]+$/ && name !~ /\.\./) {
        f = w "/" substr(name, 7); d = f; sub(/\/[^\/]*$/, "", d)
        system("mkdir -p \"" d "\"")
      } else if (name == "words" || name == "run") {
        f = s "/" name
      } else if (name == "floor: contains" || name == "floor: equals") {
        fl++; f = s "/floor" fl
        print (name == "floor: equals" ? "e" : "c") " floor " fl " " f > (s "/checks")
      } else if (name == "ceiling") {
        cl++; f = s "/ceiling" cl
        print "x ceiling " cl " " f > (s "/checks")
      } else { exit 1 }
      printf "" > f; next
    }
    f == "" { if ($0 != "") exit 1; next }
    { print > f }
  ' "$ex"
  ok=$?
  [ -s "$t/s/words" ] && [ -f "$t/s/run" ] && grep -q '^[ce] ' "$t/s/checks" 2>/dev/null || ok=1
  if [ $ok -eq 0 ]; then
    while read -r kind what n file; do [ -n "$(cat "$file")" ] || ok=1; done < "$t/s/checks"
  fi
  if [ $ok -ne 0 ]; then
    verdict="failed $ex: form"
  else
    # Run with an empty stdin and one stream for stdout and stderr, and with
    # no HYP_ variable, so the run sees only what its example sets.
    (
      for v in $(env | sed -n 's/^\(HYP_[A-Za-z0-9_]*\)=.*/\1/p'); do unset "$v"; done
      cd "$t/w" && exec sh "$t/s/run"
    ) > "$t/out" 2>&1 < /dev/null
    code=$?
    if [ -s "$t/out" ] && [ -n "$(tail -c 1 "$t/out")" ]; then echo >> "$t/out"; fi
    echo "exit $code" >> "$t/out"
    verdict="met $ex"
    while read -r kind what n file; do
      case $kind in
        e) cmp -s "$file" "$t/out" ;;
        c) has "$t/out" "$file" ;;
        x) ! has "$t/out" "$file" ;;
      esac || { verdict="failed $ex: $what $n"; break; }
    done < "$t/s/checks"
    if [ -n "$keep" ]; then
      mkdir -p "$(dirname "$keep/${ex#/}")" && cp "$t/out" "$keep/${ex#/}.out"
    fi
  fi
  echo "$verdict"
  case $verdict in met*) ;; *) all=1 ;; esac
  rm -rf "$t"
done
exit $all
