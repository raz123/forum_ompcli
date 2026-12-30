# Live rematch provenance — `reason-moral-truths-rematch-20261230`

**Rematch** of the prior ompcli live run
([`../live-reason-moral-truths-ompcli/`](../live-reason-moral-truths-ompcli/provenance.md),
session `reason-moral-truths-ompcli-20261230`). Distinct from historical
Debate 05 (same motion text; not a continuation or reconstruction; Debate 05
remains `continuation_pending_missing_source_state`) and from the prior live
run (new session, new transcript). Prior records — debates/02–05 and both
prior live runs — untouched.

## Why this rematch exists (prior run's defects → fixes)

| Prior defect | Fix this run |
|---|---|
| Evidence 22/22 `unreviewed` | Real neutral review by a third omp agent before ballots (below) |
| Rounds 3–5 circularly repeated R1–R2 | Forced-novelty instruction frozen in config; compliance checked per round (below) |
| Same (default) model both sides | Genuinely distinct models per side, plus a third for the reviewer (below) |

## Models (genuinely distinct)

Investigated via `omp models` (OpenCode Go catalog, 34 models). Wrapper
`scripts/omp-agent.sh` already supported a global `OMP_MODEL` env var; it was
minimally extended with a per-invocation `--model VALUE` / `--model=VALUE`
argument (overrides env) so each side's agents config can name its own model.

- **FOR**: `muse-ember-1.1` — `omp-agent.sh --side FOR --model muse-ember-1.1`
- **AGAINST**: `glm-5.3` — `omp-agent.sh --side AGAINST --model glm-5.3`
- **Evidence reviewer**: `deepseek-v4-pro` — a third, independent omp agent
  (direct `omp -p` invocation, distinct neutral prompt), applied via the
  engine's `review` CLI. Ballot/ratification evaluators are each side's own
  agent, per engine design, so they inherit that side's model.

## Novelty instruction + compliance

Frozen into the session config `special_instructions`: R1 = core positions;
every later round must introduce at least one **new** premise/argument absent
from prior rounds, must not repeat prior-round text, and must state the new
premise explicitly (with per-side injection examples). Compliance, per round
(each submission self-labels its new premise; operator verified):

- FOR: R2 pre-khitab hukm cases · R3 dominion-variation invariance +
  first-order/meta level distinction · R4 horizontal waivable claim-relations
  (Premise E) · R5 issuer-is-not-sovereign performative demands (Premise F)
- AGAINST: R2 entitlement-under-dominion (mulk) + underdetermination ·
  R3 judex in causa sua / Alston epistemic circularity + essential-vs-deontic
  distinction · R4 demand-structure analysis (Premise E) · R5 bridge-norm
  circularity (Premise F)

## Evidence review (third-model doctrinal-accuracy assessment, before ballots; reviewer notes state no page-level verification)

After round 5, all 35 ledger entries were sent to the neutral reviewer agent
(`deepseek-v4-pro`), instructed to verify each claim against its cited
work/locus from knowledge only, to return `supports`/`contradicts`/
`inconclusive`, to mark unverifiable exact loci `inconclusive`, and never to
invent verification. Reviews were applied through the engine, then the ledger
was frozen (`finalize-evidence`) **before** any ballot was cast.

Outcome counts (honest): **31 supports, 0 contradicts, 4 inconclusive,
0 unreviewed** (of 35). The 4 inconclusive are constructed/thought-experiment
claims with no verifiable textual locus. Limitation: the reviewer consulted
its own knowledge only — no external lookups, no page-level verification;
per-item notes in `export.json` record the basis and the uncertainty. That is
still strictly more verification than the prior run's blanket `unreviewed`,
and no outcome was invented by the operator.

## Lifecycle

Build (`go build`), `forum create` (rubric `logical`, max 5 rounds,
§21 scope guardrails frozen in config) → rounds 1–5 (blind packets; both-request
early end was available from round 2 but FOR never requested end, so the cap
closed debate) → evidence review + freeze → independent concurrent ballots →
preliminary verdict → ratifications. No consensus forced.

## Result (exactly as engine computed)

| Item | Value |
|---|---|
| Rounds | 5 of 5 (cap; AGAINST `request_end` in R5 only) |
| Evidence | 35 entries (FOR 18, AGAINST 17); reviewed 31/0/4 (supports/contradicts/inconclusive) |
| Ballot FOR evaluator | vote AGAINST; FOR 71.50, AGAINST 80.50 |
| Ballot AGAINST evaluator | vote AGAINST; FOR 78.00, AGAINST 84.00 |
| Votes | FOR 0, AGAINST 2, TIE 0 → `unanimous` (no tiebreak) |
| Average scores | FOR **74.75**, AGAINST **82.25** |
| Winner / basis | **AGAINST** / `unanimous_vote` |
| Ratification | FOR accepted, AGAINST accepted → **MUTUAL_AGREEMENT** |

## Files

- [`transcript.md`](transcript.md), [`export.json`](export.json), [`record.json`](record.json)
- Raw session `sessions/reason-moral-truths-rematch-20261230/` is gitignored
  runtime state (exports-only precedent).

## Limits

One live run; three distinct models but all via the same omp/OpenCode Go
transport. Reviewer verification is model-knowledge only (no page-level source
checks). Nothing here settles the motion.
