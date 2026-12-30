#!/usr/bin/env bash
# Forum command-provider bridge backed by the local omp CLI.
#
# The Go command agent (provider "command") writes one debate packet as JSON
# to this script's stdin and expects a single JSON object on stdout:
#
#   stdin  -> {"protocol_version":"1.0","kind":"round|ballot|ratification", ...}
#   stdout -> {"protocol_version":"1.0", ...}   (Submission / Ballot / Ratification)
#
# The packet's own response_instructions field already contains the protocol
# schema and phase rules, so the prompt below only frames the role and demands
# a bare JSON reply. omp is invoked in non-interactive print mode (-p), with
# tools disabled so the model can only reason and answer.
#
#   OMP_MODEL optional model passed as --model (default: omp's own default)
#   --model VALUE overrides OMP_MODEL for this invocation only (per-side model)
set -euo pipefail

side=""
model_override=""
while [ $# -gt 0 ]; do
  case "$1" in
    --side)
      side="${2:?--side requires a value (FOR|AGAINST)}"
      shift 2
      ;;
    --model)
      model_override="${2:?--model requires a value}"
      shift 2
      ;;
    --model=*)
      model_override="${1#--model=}"
      shift
      ;;
    *)
      echo "omp-agent.sh: unknown argument: $1 (only --side FOR|AGAINST [--model VALUE] is supported)" >&2
      exit 2
      ;;
  esac
done
case "$side" in
  FOR|AGAINST) ;;
  *)
    echo "omp-agent.sh: --side FOR|AGAINST is required" >&2
    exit 2
    ;;
esac

omp_bin="${OMP_BIN:-omp}"
if ! command -v "$omp_bin" >/dev/null 2>&1; then
  echo "omp-agent.sh: '$omp_bin' not found on PATH." >&2
  echo "Install the omp CLI and ensure it is on PATH, or set OMP_BIN to its location." >&2
  exit 127
fi

packet="$(cat)"

kind="$(printf '%s' "$packet" | sed -n 's/.*"kind"[[:space:]]*:[[:space:]]*"\([A-Za-z]*\)".*/\1/p' | sed -n '1p')"
case "$kind" in
  round)         expected="submission" ;;
  ballot)        expected="ballot" ;;
  ratification)  expected="ratification" ;;
  *)             expected="required response" ;;
esac

script_dir="$(cd "$(dirname "$0")" && pwd)"
repo_root="$(dirname "$script_dir")"

tmpdir="$(mktemp -d)"
trap 'rm -rf "$tmpdir"' EXIT
prompt_file="$tmpdir/prompt.txt"
{
  printf 'You are the %s agent in FORUM, a structured multi-agent debate platform speaking protocol 1.0.\n\n' "$side"
  printf 'You receive exactly one debate packet below (kind: %s).\n' "${kind:-unknown}"
  printf 'Follow the packet''s response_instructions field exactly; it contains the schema and the rules for this turn.\n\n'
  printf 'Reply with EXACTLY ONE raw JSON object — the %s — and nothing else.\n' "$expected"
  printf 'No prose before or after, no markdown code fences, no commentary.\n\n'
  printf '%s\n' "$packet"
} > "$prompt_file"

model_args=()
if [ -n "$model_override" ]; then
  model_args=(--model "$model_override")
elif [ -n "${OMP_MODEL:-}" ]; then
  model_args=(--model "$OMP_MODEL")
fi

# -p: non-interactive print mode (process the prompt and exit).
# --no-session: ephemeral, no session files written.
# --no-tools/--no-lsp/--no-pty: the model may only read the prompt and answer.
# --cwd: deterministic working directory regardless of where forum runs.
# stdin: omp treats a pipe on stdin as "prompt coming from stdin" and blocks
# until EOF even after the packet was consumed, so feed it /dev/null instead;
# the packet travels via the @prompt_file message.
"$omp_bin" -p --no-session --no-tools --no-lsp --no-pty \
  --cwd "$repo_root" \
  "${model_args[@]+"${model_args[@]}"}" \
  "@$prompt_file" \
  < /dev/null
