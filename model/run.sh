#!/bin/sh
# run.sh <machine.dl> <program> <log file> <actor> <act> [argument...]
#
# The shell of the hyp model: the only part with an order. It decides nothing.
#   1. It gives the log and the call to one evaluation of the machine.
#   2. It adds to the log the events that the evaluation says to keep.
#   3. It evaluates the log after the call, with no call, for the offers.
#   4. It prints the rows of both, and ends with the exit code that the first gave.
# An evaluation that gives an error or a warning stops the call: exit 2, and the log is not changed.
set -eu
case $(souffle --version 2>&1) in *"Version: 2.5"*) ;; *) echo "run.sh needs Soufflé 2.5" >&2; exit 2;; esac
[ $# -ge 5 ] ||{ echo "usage: run.sh <machine.dl> <program> <log file> <actor> <act> [argument...]" >&2; exit 2; }
src=$1 program=$2 log=$3 actor=$4 act=$5
shift 5
model=$(cd "$(dirname "$0")" && pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
touch "$log"

# inputs <folder> <log file> [act]: the facts of one evaluation
inputs() {
  mkdir "$1"
  cp "$2" "$1/event.facts"
  printf '%s\n' "$actor" > "$1/actor.facts"
  printf '%s\n' "$program" > "$1/program.facts"
  : > "$1/call.facts"
  : > "$1/arg.facts"
}

# evaluate <folder>: one evaluation; any message of Soufflé stops the call
evaluate() {
  if ! souffle -F "$1" -D "$1" -I "$model" "$src" > "$1/messages" 2>&1 || [ -s "$1/messages" ]; then
    cat "$1/messages" >&2
    exit 2
  fi
}

inputs "$work/call" "$log"
printf '%s\n' "$act" > "$work/call/call.facts"
i=1
for a in "$@"; do printf '%s\t%s\n' "$i" "$a" >> "$work/call/arg.facts"; i=$((i + 1)); done
evaluate "$work/call"

cat "$work/call/kept.csv" >> "$log"

inputs "$work/after" "$log"
evaluate "$work/after"

# an accepted call shows the facts of each relation that the machine outputs
shown() {
  [ "$(cat "$work/call/exit.csv")" = 0 ] || return 0
  for f in "$work/call"/*.csv; do
    rel=$(basename "$f" .csv)
    case $rel in kept|row|exit) continue;; esac
    awk -v r="$rel" 'BEGIN { OFS = "\t" } { gsub(/\t/, " "); print 4, 0, r " " $0 }' "$f"
  done
}
{ cat "$work/call/row.csv"; shown; cat "$work/after/row.csv"; } | sort -t "$(printf '\t')" -k1,1n -k2,2n -k3,3 | cut -f3
exit "$(cat "$work/call/exit.csv")"
