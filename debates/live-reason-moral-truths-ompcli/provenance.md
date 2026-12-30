# Live debate provenance — `reason-moral-truths-ompcli-20261230`

New ompcli live run, **2026-12-30**. Distinct from historical Debate 05: not a
continuation or reconstruction; Debate 05 remains
`continuation_pending_missing_source_state`
([`../05-reason-moral-truths/record.json`](../05-reason-moral-truths/record.json),
sha256 `6a17b677…eb499`, byte-identical before/after — `git diff` empty).

## How it was run

- Engine: this repo at commit `d59d134eb1d0e3e783fa68a32e8a2493bc4bd516`;
  `go build -o forum ./cmd/forum`, then `forum create` + `forum run`.
- Agents: two independent omp agents (`omp -p` via `scripts/omp-agent.sh`,
  provider `command`, omp 19.9.0, default model), run concurrently by the
  engine with blind same-round packets (no same-round peeking). Each call:
  tools disabled, packet framed by the wrapper, exactly one JSON reply
  validated by the engine.
- Session `reason-moral-truths-ompcli-20261230`, rubric `logical`
  (logic 60%, rebuttal 20%, evidence 10%, intellectual honesty 10%),
  max rounds 5 (capped at 5 to bound time; both agents in fact set
  `request_end=true` in round 5, so early termination closed it).
- Scope guardrails frozen into config: epistemic independence only (not
  ontological independence from God); value/obligation/knowledge of commands/
  accountability distinguished; no claim that reason establishes all religious
  duties or replaces revelation; Mu'tazilite + Ash'ari (al-Juwayni, al-Ghazali)
  represented without caricature.

## Lifecycle

Rounds 1–5 → evidence review (default `UnreviewedReviewer`: all 22 entries
`unreviewed`, honestly — no external verification performed, no citation
checked or invented by the operator) → ledger frozen → independent concurrent
ballots → preliminary verdict → ratifications. No consensus forced.

## Result (exactly as engine computed)

| Item | Value |
|---|---|
| Rounds | 5 of 5 (both `request_end` round 5) |
| Evidence entries | 22 (11 FOR, 11 AGAINST proposals: 2/3, 2/2, 2/2, 2/2, 3/2 per round); all `unreviewed` |
| Ballot FOR evaluator | vote AGAINST; FOR 69.00, AGAINST 79.00 |
| Ballot AGAINST evaluator | vote FOR; FOR 78.00, AGAINST 61.00 |
| Per-rubric averages | FOR ev 5.5/logic 7.5/reb 7.5/ih 8.0; AGAINST ev 6.0/logic 7.0/reb 7.0/ih 8.0 |
| Votes | FOR 1, AGAINST 1, TIE 0 → `split` |
| Average scores | FOR **73.50**, AGAINST **70.00** |
| Winner / basis | **FOR** / `average_scores_tiebreak` (dissent: FOR evaluator) |
| Ratification | FOR rejected, AGAINST accepted → **ONE_SIDED_RATIFICATION** |

Each evaluator voted against its own side. The verdict is a score tiebreak on
a split ballot, not consensus; FOR's ratification rejection is recorded
verbatim in the transcript/export.

## Files

- [`transcript.md`](transcript.md) — human-readable export (both sides per round).
- [`export.json`](export.json) — machine-readable export.
- [`record.json`](record.json) — structured summary.
- Raw session under `sessions/reason-moral-truths-ompcli-20261230/` is
  gitignored runtime state, not committed (following the earlier live-debate
  precedent of committing exports only).

## Limits

One live run, two omp agents at default settings; philosophical citations are
agent-proposed and all `unreviewed`. Nothing here settles the motion.
