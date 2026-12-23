#!/bin/sh
# Runs a command and logs how long it took (see mise.toml).
#
#   scripts/timed.sh NAME COMMAND [ARG...]
#
# Appends one row to .cache/timings/runs.tsv: start time, NAME, wall
# seconds, exit code, branch, commit, dirty tree, CPUs, load average at
# the start, and the task variables that change the run. Ctrl-C is
# logged too, as exit 130. Exits with the command's own code.

name=$1
shift

root=$(cd "$(dirname "$0")/.." && pwd)
dir="$root/.cache/timings"
log="$dir/runs.tsv"
mkdir -p "$dir"
if [ ! -s "$log" ]; then
	printf 'started\ttarget\tseconds\texit\tbranch\tcommit\tdirty\tcpus\tload\tvars\n' > "$log"
fi

started=$(date -u '+%Y-%m-%dT%H:%M:%SZ')
branch=$(git -C "$root" rev-parse --abbrev-ref HEAD 2> /dev/null || echo -)
commit=$(git -C "$root" rev-parse --short HEAD 2> /dev/null || echo -)
dirty=no
if [ -n "$(git -C "$root" status --porcelain --untracked-files=no 2> /dev/null)" ]; then
	dirty=yes
fi
cpus=$(getconf _NPROCESSORS_ONLN 2> /dev/null || echo -)
# macOS: "{ 2.10 1.98 1.75 }"; Linux: /proc/loadavg. First number only.
load=$(sysctl -n vm.loadavg 2> /dev/null | tr -d '{}' | awk '{print $1}')
if [ -z "$load" ] && [ -r /proc/loadavg ]; then
	load=$(cut -d' ' -f1 /proc/loadavg)
fi
vars="SIMS=${SIMS:-} FUZZTIME=${FUZZTIME:-}"

# A handler, not an ignore: the command still gets Ctrl-C, and the
# row is still written after it stops.
trap ':' INT TERM
start=$(date +%s)
"$@"
code=$?
seconds=$(($(date +%s) - start))

printf '%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n' \
	"$started" "$name" "$seconds" "$code" "$branch" "$commit" "$dirty" "$cpus" "${load:--}" "$vars" >> "$log"
printf 'timing: %s took %dm%02ds (exit %s), logged in .cache/timings/runs.tsv\n' \
	"$name" $((seconds / 60)) $((seconds % 60)) "$code"
exit "$code"
