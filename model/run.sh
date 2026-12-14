#!/bin/sh
# run.sh <machine.dl> <log file> <actor> <act> [argument...]
#
# The shell of the hyp model: the only part with an order. It decides nothing.
#   1. It gives the log and the call to one evaluation of the machine.
#   2. When the evaluation says to keep the call, it appends the call, as it came, to the log.
#   3. It evaluates the log after the call, with no call, for the offers.
#   4. It prints the rows of both, with the facts that an accepted call shows,
#      and ends with the exit code that the first gave.
# A log is lines, and only this shell appends to it: line n is event n, with its actor, act and arguments.
# An evaluation that gives an error or a warning stops the call: exit 2, and the log is not changed.
set -eu
case $(souffle --version 2>&1) in *"Version: 2.5"*) ;; *) echo "run.sh needs Soufflé 2.5" >&2; exit 2;; esac
[ $# -ge 4 ] || { echo "usage: run.sh <machine.dl> <log file> <actor> <act> [argument...]" >&2; exit 2; }
src=$1 log=$2 actor=$3 act=$4
shift 4
model=$(cd "$(dirname "$0")" && pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
touch "$log"
tab=$(printf '\t')

# inputs <folder>: the log as facts, and an empty call
inputs() {
  mkdir "$1"
  awk -F '\t' -v OFS='\t' -v ev="$1/event.facts" -v ar="$1/arg.facts" \
    '{ print NR, $1, $2 > ev; for (i = 3; i <= NF; i++) print NR, i - 2, $i > ar }' "$log"
  touch "$1/event.facts" "$1/arg.facts" "$1/call.facts"
  printf '%s\n' "$actor" > "$1/actor.facts"
}

# evaluate <folder>: one evaluation; any message of Soufflé stops the call
evaluate() {
  if ! souffle -F "$1" -D "$1" -I "$model" "$src" > "$1/messages" 2>&1 || [ -s "$1/messages" ]; then
    cat "$1/messages" >&2
    exit 2
  fi
}

# the call: the number it would take in the log, its act, and its arguments
n=$(($(wc -l < "$log") + 1))
inputs "$work/call"
printf '%s\t%s\n' "$n" "$act" > "$work/call/call.facts"
i=1
for a in "$@"; do printf '%s\t%s\t%s\n' "$n" "$i" "$a" >> "$work/call/arg.facts"; i=$((i + 1)); done
evaluate "$work/call"

if [ -s "$work/call/kept.csv" ]; then
  line="$actor$tab$act"
  for a in "$@"; do line="$line$tab$a"; done
  printf '%s\n' "$line" >> "$log"
fi

inputs "$work/after"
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
{ cat "$work/call/row.csv"; shown; cat "$work/after/row.csv"; } | sort -t "$tab" -k1,1n -k2,2n -k3,3 | cut -f3
exit "$(cat "$work/call/exit.csv")"
