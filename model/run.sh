#!/bin/sh
# run.sh <machine.dl> <log file> <actor> <act> [argument...]
#
# The shell of the hyp model: the only part with an order. It decides nothing.
#   1. It writes the call as the line that the log would keep, and gives the log and that line,
#      both read by one awk text, to one evaluation of the machine.
#   2. When the evaluation says to keep the call, it appends that line to the log.
#   3. It evaluates the log after the call, with no call, for the offers.
#   4. It prints each fact of each output of both evaluations, as "relation columns",
#      and exits 0 when the first gave accepted, and 1 when it did not.
# A log is lines, and only this shell appends to it: line n is event n, with its actor, act and arguments.
# A word of the call that holds a tab or a newline, or an evaluation that gives an error or a warning,
# stops the call: exit 2, and the log is not changed.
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
nl='
'

# a word of the call that holds a tab or a newline cannot be one field of a line of the log
for w in "$actor" "$act" "$@"; do
  case $w in *"$tab"*|*"$nl"*) echo "run.sh: a word of the call holds a tab or a newline" >&2; exit 2;; esac
done

# inputs <folder> [line file]: the log as facts, and the call's line, read by the same awk text.
# Line n of the log is event n. The line of the line file is the call, numbered after the log.
inputs() {
  mkdir "$1"
  awk -F '\t' -v OFS='\t' -v ev="$1/event.facts" -v ca="$1/call.facts" -v ar="$1/arg.facts" \
    '{ if (FILENAME == ARGV[1]) print NR, $1, $2 > ev; else print NR, $2 > ca
       for (i = 3; i <= NF; i++) print NR, i - 2, $i > ar }' "$log" ${2:+"$2"}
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

# the call, as the line that the log would keep
line="$actor$tab$act"
for a in "$@"; do line="$line$tab$a"; done
printf '%s\n' "$line" > "$work/line"
inputs "$work/call" "$work/line"
evaluate "$work/call"

if [ -s "$work/call/kept.csv" ]; then
  cat "$work/line" >> "$log"
fi

inputs "$work/after"
evaluate "$work/after"

# show <folder>: each fact of each output of one evaluation, as "relation columns"
show() {
  for f in "$1"/*.csv; do
    awk -v r="$(basename "$f" .csv)" '{ gsub(/\t/, " "); print r ($0 == "()" ? "" : " " $0) }' "$f"
  done | sort
}
show "$work/call"
show "$work/after"
[ -s "$work/call/accepted.csv" ]
