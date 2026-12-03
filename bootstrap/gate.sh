#!/bin/sh
# The kernel's gate. Run it from the repository root.
#
#   sh bootstrap/gate.sh h0   Before any kernel code. Makes plans/kernel-h0 and
#                             checks that every example fails there at floor 1.
#   sh bootstrap/gate.sh      On the finished build. Runs the checks V1 to V8 and
#                             ends with GATE PASS, or with GATE FAIL and the first
#                             check that failed.
#
# It writes only under plans/gate/, plans/kernel-h0 and plans/kernel-build, and
# the binary ./hyp. It makes the mutants itself: a mutant is a copy of the build
# with a statement put first in one or more guard functions.
set -u
J=fa9fc3e6ff5e8cc24b0284003f488d58fe1d1a18f0a7c5b9c7f93171ccf5e98e
E=c880e11c9b8ca3a9e407fec1cf100432a7a5a94bbb61f169ddbada96b89d08ae
GUARDS='OwnerActs KnownHyp Lines Kind AddsOnly Stable Met NotEnded'
G=plans/gate

fail() { echo "GATE FAIL: $*"; exit 1; }
pass() { echo "pass $*"; }
mkbuild() { rm -rf "$1" && mkdir -p "$1" && for p in go.mod go.sum cmd internal; do if [ -e "$p" ]; then cp -R "$p" "$1/"; fi; done; }
title() { case $1 in OwnerActs) echo 'Owner acts' ;; KnownHyp) echo 'Known hyp' ;; AddsOnly) echo 'Adds only' ;; NotEnded) echo 'Not ended' ;; *) echo "$1" ;; esac; }

# inject BUILD FUNC STATEMENT: put STATEMENT first in the body of FUNC.
inject() {
	f=$(grep -rl --include='*.go' "^func $2(" "$1/cmd" "$1/internal" 2>/dev/null | grep -v '_test\.go$')
	[ -n "$f" ] && [ "$(echo "$f" | wc -l)" -eq 1 ] || fail "mutant: func $2 must be declared once"
	awk -v fn="func $2(" -v st="$3" '{ print } index($0, fn) == 1 && /\{$/ && !d { print "\t" st; d = 1 } END { exit !d }' \
		"$f" > "$f.new" || fail "mutant: the declaration of func $2 must be one line that ends in {"
	mv "$f.new" "$f"
}
mutant() { mkbuild "$G/mut-$1"; echo "$G/mut-$1"; }
met() { grep -c '^met ' "$1"; }

[ -f bootstrap/judge.sh ] || { echo "gate: run it from the repository root"; exit 2; }
EX=$(ls bootstrap/examples/*/*.txtar)
N=$(echo "$EX" | wc -l | tr -d ' ')
mkdir -p "$G"

# V1. The judge and the examples keep their frozen bytes.
[ "$(shasum -a 256 bootstrap/judge.sh | cut -c 1-64)" = "$J" ] || fail "V1: bootstrap/judge.sh differs from its frozen hash"
[ "$( (cd bootstrap && find examples -type f | LC_ALL=C sort | xargs shasum -a 256) | shasum -a 256 | cut -c 1-64)" = "$E" ] ||
	fail "V1: bootstrap/examples differs from its frozen hash"

# Rows. Every state, move, guard and prints line of the spec names an example that checks it.
awk 'FNR == 1 { w = 0 } /^-- words --$/ { w = 1; next } w && /^Rows: / { n = split(substr($0, 7), a, "; "); for (i = 1; i <= n; i++) print a[i] } /^-- / { w = 0 }' $EX |
	sort -u > "$G/tags.txt"
sed -n '/^-- floor: equals --$/,$p' bootstrap/examples/line-10/spec-prints-the-machine.txtar | grep -E '^(state|move|guard|prints) ' |
	sed 's/:.*//' | sort -u > "$G/rows.txt"
comm -23 "$G/rows.txt" "$G/tags.txt" > "$G/untested.txt"
[ -s "$G/untested.txt" ] && fail "rows: no example names $(tr '\n' ',' < "$G/untested.txt")"
pass "V1 freeze, and every state, move, guard and prints row has an example"

if [ "${1:-}" = h0 ]; then
	if [ -e cmd ] || [ -e internal ]; then fail "V2: kernel code exists; the baseline runs before any code"; fi
	mkbuild plans/kernel-h0
	sh bootstrap/judge.sh plans/kernel-h0 $EX > "$G/v2.txt"
	k=$(grep -c ': floor 1$' "$G/v2.txt")
	[ "$k" -eq "$N" ] || fail "V2: $k of $N examples fail at floor 1 on plans/kernel-h0; see $G/v2.txt"
	pass "V2 baseline: $N of $N examples fail at floor 1 on plans/kernel-h0"
	echo "GATE PASS h0"
	exit 0
fi

[ -d plans/kernel-h0 ] || fail "V2: plans/kernel-h0 is missing; run sh bootstrap/gate.sh h0 before any code"
base=$(git merge-base main HEAD) || fail "V1: no merge base with main"
git diff --quiet "$base" -- bootstrap || fail "V1: this branch changes files under bootstrap/"

# The code passes its own checks, and declares each guard once.
go vet ./... > "$G/vet.txt" 2>&1 || fail "go vet; see $G/vet.txt"
go test ./... -count=1 > "$G/test.txt" 2>&1 || fail "go test; see $G/test.txt"
for g in $GUARDS; do
	k=$(grep -rn --include='*.go' "^func guard$g(" cmd internal | grep -vc '_test\.go:')
	[ "$k" -eq 1 ] || fail "guards: func guard$g is declared $k times; it must be declared once"
done
pass "go vet, go test, and one declaration for each guard"

# V3. The build meets every example.
mkbuild plans/kernel-build
sh bootstrap/judge.sh -o "$G/v7a" plans/kernel-build $EX > "$G/v3.txt"
[ "$(met "$G/v3.txt")" -eq "$N" ] || fail "V3: $(met "$G/v3.txt") of $N met; first: $(grep -v '^met ' "$G/v3.txt" | head -1)"
pass "V3 met: $N of $N"

# V8. No v2 names in the code, and the standard library only.
grep -rnE 'Probe|origin/HEAD|rev-parse|merge-tree|worktree|kept model|statechart|RowTree|DirTreeHash|ulid|ULID' cmd internal > "$G/v8.txt" &&
	fail "V8: v2 names in the code: $(head -3 "$G/v8.txt" | tr '\n' ' ')"
grep -q '^require' go.mod && fail "V8: go.mod requires a module; the kernel uses the standard library only"
pass "V8 words"

# V4. Twins: with every guard allowing, each refusal example fails;
# with every guard refusing, each example that expects no refusal fails.
R=$(grep -l -E '^refused: (Owner acts|Known hyp|Lines|Kind|Adds only|Stable|Met|Not ended):' $EX)
A=$(awk '/^-- ceiling --$/ { c = 1; next } c && $0 == "refused" { print FILENAME } { c = 0 }' $EX | sort -u)
m=$(mutant allow-all)
for g in $GUARDS; do inject "$m" "guard$g" 'return nil'; done
sh bootstrap/judge.sh "$m" $R > "$G/v4-allow.txt"
[ "$(met "$G/v4-allow.txt")" -eq 0 ] || fail "V4: with every guard allowing, still met: $(grep '^met ' "$G/v4-allow.txt" | head -3 | tr '\n' ' ')"
m=$(mutant refuse-all)
for g in $GUARDS; do inject "$m" "guard$g" 'panic("refused: every guard refuses")'; done
sh bootstrap/judge.sh "$m" $A > "$G/v4-refuse.txt"
[ "$(met "$G/v4-refuse.txt")" -eq 0 ] || fail "V4: with every guard refusing, still met: $(grep '^met ' "$G/v4-refuse.txt" | head -3 | tr '\n' ' ')"
pass "V4 twins"

# V5. Each guard turned off fails an example and fails go test.
# A clock in status fails the example that compares two folders.
for g in $GUARDS; do
	m=$(mutant "guard$g")
	inject "$m" "guard$g" 'return nil'
	hit=
	for e in $(grep -l "refused: $(title "$g"):" $EX) $EX; do
		if ! sh bootstrap/judge.sh "$m" "$e" > /dev/null; then hit=$e; break; fi
	done
	[ -n "$hit" ] || fail "V5: no example fails with guard$g turned off"
	(cd "$m" && go test ./... -count=1 > "../v5-guard$g-test.txt" 2>&1) && fail "V5: go test passes with guard$g turned off"
	pass "V5 guard$g off: $hit fails, and go test fails"
done
m=$(mutant clock)
cat > "$m/cmd/hyp/zz_clock_mutant.go" <<'EOF'
package main

import (
	"fmt"
	"os"
	"time"
)

func init() {
	if len(os.Args) > 1 && os.Args[1] == "status" {
		fmt.Println("time:", time.Now().UnixNano())
	}
}
EOF
sh bootstrap/judge.sh "$m" bootstrap/examples/line-2/same-output-in-two-folders.txtar > "$G/v5-clock.txt" &&
	fail "V5: line-2/same-output-in-two-folders is met with a clock in status"
pass "V5 clock"

# V6. hyp try and judge.sh give the same verdicts.
CGO_ENABLED=0 go build -trimpath -buildvcs=false -o hyp ./cmd/hyp || fail "V6: go build of ./hyp failed"
for b in plans/kernel-build "$G/mut-allow-all" "$G/mut-refuse-all"; do
	sh bootstrap/judge.sh "$b" $EX | sed -E 's#^(met|failed) bootstrap/examples/(line-[0-9]+/[a-z0-9-]+)\.txtar.*#\1 \2#' | sort > "$G/v6-judge.txt"
	./hyp try bootstrap/examples "$b" | grep -E '^(met|failed) draft ' | awk '{ print $1, $3 }' | sort > "$G/v6-hyp.txt"
	cmp -s "$G/v6-judge.txt" "$G/v6-hyp.txt" || fail "V6: hyp try and judge.sh differ on $b; see $G/v6-judge.txt and $G/v6-hyp.txt"
done
pass "V6 two judges"

# V7. A folder build never runs git, and the output does not depend on the
# time zone, the language, HOME or TMPDIR.
mkdir -p "$G/stub"
printf '#!/bin/sh\necho "$*" >> "%s/git-calls.txt"\nexit 99\n' "$PWD/$G" > "$G/stub/git"
chmod +x "$G/stub/git"
: > "$G/git-calls.txt"
L=$(echo "$EX" | grep -v 'line-1/commit-and-folder-are-one-build')
rm -rf "$G/v7a" "$G/v7b"
PATH="$PWD/$G/stub:$PATH" sh bootstrap/judge.sh -o "$G/v7a" plans/kernel-build $L > "$G/v7a.txt" ||
	fail "V7: an example fails with git stubbed out; see $G/v7a.txt"
[ -s "$G/git-calls.txt" ] && fail "V7: hyp ran git on a folder build: $(head -3 "$G/git-calls.txt" | tr '\n' ' ')"
t1=$(mktemp -d) && t2=$(mktemp -d) || fail "V7: mktemp"
GOCACHE=$(go env GOCACHE) GOMODCACHE=$(go env GOMODCACHE) GOPATH=$(go env GOPATH) \
	TZ=Pacific/Kiritimati LANG=C LC_ALL=C HOME="$t1" TMPDIR="$t2" PATH="$PWD/$G/stub:$PATH" \
	sh bootstrap/judge.sh -o "$G/v7b" plans/kernel-build $L > "$G/v7b.txt" ||
	fail "V7: an example fails with another TZ, LANG, HOME and TMPDIR; see $G/v7b.txt"
diff -r "$G/v7a" "$G/v7b" > "$G/v7-diff.txt" || fail "V7: the outputs differ; see $G/v7-diff.txt"
pass "V7 bytes only"

echo "GATE PASS"
