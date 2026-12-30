# Provenance — `ghadir-khumm-shia-sunni` (session `ghadir-khumm-staged-20261230`)

New expert debate format: tradition vs tradition. **Side mapping everywhere: FOR = Shia tradition, AGAINST = Sunni tradition.** Motion: "At Ghadir Khumm, the Prophet Muhammad designated Ali ibn Abi Talib as mawla with authority implying succession/leadership after him." Distinct from all prior debates (02–05 and prior live runs); prior records untouched. A held, uncommitted rematch2 session from a parent run also sits in the tree (gitignored) and was left untouched and excluded from this commit.

## Method (honest)

- **Research phase first.** The engine has no dossier stage, so dossiers were produced by two pre-round agent calls (packet-style prompts via `omp -p --no-tools`, one per side, before any round), frozen in the session dir (`dossier-FOR.md`, `dossier-AGAINST.md`, gitignored runtime state) and reproduced in `transcript.md`'s header and summarised in `record.json` (`dossiers.field`). Their key loci were also embedded in the frozen config `special_instructions`. No engine code or state machine was hacked; zero engine code changes in this commit.
- **Lifecycle (staged, manual submissions through the engine CLI):** `create` (config hash `255321f3…`) → advance → 5 rounds (blind packets; novelty instruction enforced; each round `evidence_challenges` filed against the opponent's prior-round evidence) → advance → `EVIDENCE_REVIEW` (neutral reviewer, below) → `finalize-evidence` → independent ballots (each side's agent scores both positions; rationales cite ledger IDs) → preliminary verdict → ratifications. No consensus forced.
- An earlier non-staged attempt auto-finalized its ledger before review, making in-phase review impossible; it was abandoned unedited/uncommitted and this staged session was run instead. No `state.json` was ever directly edited.

## Models (distinct per side, as prior rematch)

- FOR (Shia): `muse-ember-1.1` via `scripts/omp-agent.sh --side FOR`
- AGAINST (Sunni): `glm-5.3` via `scripts/omp-agent.sh --side AGAINST`
- Evidence reviewer: `deepseek-v4-pro` (third, neutral model), reviews applied via `forum review` in the `EVIDENCE_REVIEW` phase.

## Dossier sources (top works, with uncertainties in dossiers themselves)

- Shia: al-Kafi (al-Kulayni), *Usul*, *Kitab al-Hujja* (approx 1:287–292, Dar al-Kutub ed.; hadith numbering uncertain); al-Amini, *al-Ghadir* vol. 1; *Bihar al-Anwar* (al-Majlisi) vol. 37 (topic-level locus).
- Sunni: Sahih Muslim (Zayd b. Arqam, no. 2408); Sunan al-Tirmidhi (3712–3713); al-Mustadrak (al-Hakim, manaqib Ali cluster, numbering varies).

## Limits

Models rely on memorized texts; neither debaters nor the reviewer had edition/page access, and the reviewer's per-item notes say so (no page-level verification claimed). Hadith numbers are given as commonly cited and marked uncertain where edition-dependent. Ballot/ratification evaluators are each side's own agent (engine design), not neutral judges. This run settles nothing doctrinally.

## Result (exactly as engine computed)

Raw and capped scores are identical (reliability cap 1.0 both sides; `locus_missing = 0/37`).

| Item | Value |
|---|---|
| Rounds | 5 of 5 (cap; AGAINST `request_end` in R5 only) |
| Evidence | 37 entries; locus_missing 0 |
| Evidence challenges | 26 filed (FOR 13, AGAINST 13) |
| Reviewer | 28 supports, 0 contradicts, 9 inconclusive, 0 unreviewed |
| Votes | FOR 0, AGAINST 2, TIE 0 → unanimous |
| Scores (raw = capped) | FOR **67.00**, AGAINST **78.50** |
| Winner / basis | **AGAINST (Sunni tradition)** / `unanimous_vote` |
| Ratification | both accepted → **MUTUAL_AGREEMENT** |

## Files

`transcript.md` (dossiers + full transcript), `export.json`, `record.json`, this file. Raw session `sessions/ghadir-khumm-staged-20261230/` is gitignored runtime state (exports-only precedent).
