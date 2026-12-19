# Eval loop on `writer-critics`: the rounds

One hour of hill climbing on the Platform's declarative workflow Agent `writer-critics`, 2026-12-18 23:55 to 2026-12-19 about 00:55 Europe/Prague, on the cluster `platform` (kagent `1.0.2`, model `deepseek-v4.1-flash:cloud` through agentgateway, traces in Phoenix `23.1.0`). One commit for each accepted round. Raw results of every round, accepted or not: `results/`.

## The suite (frozen while climbing)

- 20 cases in `cases.jsonl`, **all synthetic**: written by hand for this run, not taken from annotated traces. Seven kinds: plain topics, questions, one-word topics, requests for another format, requests for another length, Ukrainian, facts with numbers.
- Split by `sha256(input)` inside each kind: 13 tuning cases (failures are read) and 7 held-out cases (only the score is read; the runner prints and stores no reasons for them).
- Gate graders, all deterministic, no model: the reply ends with the final draft; 60 to 120 words; one paragraph without headings or list items; approved by 3 of 3 critics; on topic (keywords of the case); Ukrainian for a Ukrainian topic; **trajectory** from the span names in Phoenix (each turn is the writer, the three critics, `gather`, `decide`; then `publish`; at most 5 turns; the same number of turns as the answer says).
- Measured beside the gate: the **first-pass rate** (a run that passes every grader after one turn), turns, model calls, tokens (`gen_ai.usage.*` of the `generate_content` spans) and seconds per run.
- Each evaluation runs every case 3 times.

## Noise floor (round 0, the unchanged document, 3 repeats)

| Set | Gate score per repeat | First-pass rate per repeat | Tokens per run, per repeat |
|---|---|---|---|
| tuning (13) | 0.77, 0.92, 1.00 | 0.46, 0.54, 0.46 | 8877, 4632, 6988 |
| held-out (7) | 1.00, 1.00, 1.00 | 0.71, 0.43, 0.57 | 6487, 8173, 9167 |

One tuning case is 0.08 of a repeat; one held-out case is 0.14. A difference inside these spreads is luck.

## Acceptance rule (written before round 1)

A candidate is kept only if all of these hold, on the mean of 3 repeats:

1. tuning first-pass rate rises by more than 0.08 over the current document;
2. tuning gate score does not fall;
3. held-out gate score does not fall, and held-out first-pass rate does not fall by more than its spread (0.28);
4. tokens per run on the tuning set do not rise.

One change to one surface for each round. The critics' standards are not a surface: making a critic easier to please would raise "approved by 3 of 3" without making the text better. The cases and the graders do not change during the climb.

## Rounds

| Round | Change | Tuning: gate / first-pass / tokens | Held-out: gate / first-pass | Decision |
|---|---|---|---|---|
| 0 | baseline: the document as the Platform runs it | 0.897 / 0.487 / 6832 | 1.000 / 0.571 | start |
| 1 | Writer: write for a general reader, plain words, explain or avoid a technical term | 0.949 / 0.462 / 4508 | 1.000 / 0.667 | **rejected** by rule 1: first-pass did not rise (0.487 to 0.462), although turns and tokens fell. The complaints about jargon went away; complaints about overstated claims remained |
| 2 | Writer: only widely accepted claims, no overstating ("many", "often", "usually"), leave out a detail you are not sure of | 1.000 / 0.744 / 3195 | 1.000 / 0.714 | **accepted**: first-pass +0.26, no gate failure in 39 runs, tokens per run less than half |
| 3 | Writer: length and form are fixed whatever the topic asks; about 90 words in several short sentences | 0.974 / 0.744 / 3907 | 1.000 / 0.667 | **rejected** by rules 1, 2 and 4: first-pass did not rise, one gate failure (124 words), tokens rose |
| 4 | Writer: the plain-language line of round 1, on top of round 2 | 0.974 / 0.795 / 3599 | 1.000 / 0.905 | **rejected** by rules 1, 2 and 4: first-pass +0.05 is inside the noise, one run ended after 5 turns with 2 of 3 critics, tokens rose. The numbers are after the correction below |

## A case was wrong, not the agent (between rounds 4 and 5)

Round 4 first scored 0.897 on the gate: the case `plain-02` failed 3 of 3 on the grader `on_topic`. The drafts were correct ("On hot days, steel and concrete expand", "expand when warmed"); the keyword list of the case accepted only `temperature`, `heat` or `thermal`. The same had happened once in round 1 with `plain-01` ("the body's defense system" for "immune").

The climb stopped. The two keyword lists were corrected in a commit of their own (`plain-01`: `immun|defen[cs]e`; `plain-02`: adds `hot|warm`), and the stored replies of rounds 0 to 4 were graded again with `wfeval regrade` (the graders are deterministic, so no model was called). The table above shows the regraded numbers. What changed: round 1 gate 0.949 to 0.974, round 4 gate 0.897 to 0.974 and first-pass 0.718 to 0.795. No decision changed. Both cases are in the tuning set; the held-out set was not touched.

## Rounds, continued

| Round | Change | Tuning: gate / first-pass / tokens | Held-out: gate / first-pass | Decision |
|---|---|---|---|---|
| 5 | Writer: before replying, read the paragraph as the three critics will | 1.000 / 0.769 / 3814 | 1.000 / 0.619 | **rejected** by rules 1 and 4: first-pass +0.03, tokens rose |
| 6 | Writer: one example paragraph on a topic outside the eval set | 1.000 / 0.744 / 3367 | 0.952 / 0.667 | **rejected** by rules 1, 3 and 4: no rise, held-out gate fell |
| 7 | Writer: the paragraph always has at least three sentences | 1.000 / 0.769 / 3704 | 0.905 / 0.667 | **rejected** by rules 1, 3 and 4 |
| 8 | Writer: explain a technical term the first time, or leave it out | 1.000 / 0.718 / 3681 | 1.000 / 0.905 | **rejected** by rules 1 and 4: tuning first-pass fell. Held-out first-pass was the best of the night, and it is not what a candidate is chosen by |
| 9 | replication: the accepted document of round 2 again, nothing changed | 1.000 / 0.692 / 3246 | 0.952 / 0.667 | confirms round 2 |
| 10 | replication: the baseline again, nothing changed | 0.923 / 0.462 / 5467 | 0.857 / 0.619 | confirms round 0 |

Six candidates in a row (rounds 3 to 8) were rejected after round 2: a plateau for changes of the Writer's instruction. The climb stopped there; with the two replications the run ended 54 minutes after it started.

## Result: before and after, two evaluations each (6 repeats)

|  | Tuning, 78 runs: gate / first-pass | Held-out, 42 runs: gate / first-pass | Turns | Model calls | Tokens per run | Seconds per run |
|---|---|---|---|---|---|---|
| baseline (rounds 0 and 10) | 71 of 78 = 0.910 / 0.474 | 39 of 42 = 0.929 / 0.595 | 2.00 | 8.0 | 6150 | 14.8 |
| accepted (rounds 2 and 9) | 78 of 78 = 1.000 / 0.718 | 41 of 42 = 0.976 / 0.690 | 1.32 | 5.3 | 3221 | 8.0 |

Turns, model calls, tokens and seconds are of the tuning set. The change is four lines in the Writer's instruction (`course/platform/components/agents/workflows/writer-critics.yaml`): make only widely accepted claims, do not overstate, leave out a detail you are not sure of.

## When each evaluation finished

Minutes after the start (23:55): round 0 at 8, round 1 at 14, round 2 at 18, round 3 at 23, round 4 at 27, round 5 at 32, round 6 at 35, round 7 at 40, round 8 at 44, round 9 at 48, round 10 at 54. One evaluation (20 cases, 3 repeats, 4 runs at a time) took 3.5 to 6 minutes.

## What this run does not show

- **The cases are synthetic and few.** 13 tuning cases: one case is 0.08 of a repeat. No case came from an annotated trace of real use.
- **The noise floor was set too low.** It came from one baseline evaluation (first-pass 0.46, 0.54, 0.46). Later evaluations of an unchanged document spread wider (round 9: 0.77, 0.54, 0.77). The rejected rounds 4, 5 and 7 (+0.03 to +0.05) are inside that noise either way; round 2 (+0.26, replicated at +0.21 against the first baseline) is outside it.
- **"Approved by 3 of 3 critics" is the agent grading itself.** The critics are nodes of the same workflow and the same model. No independent judge and no person read the 600 paragraphs for quality; the gate checks form, the path and the critics' own verdict. A Writer that makes fewer and safer claims is approved sooner, and whether the paragraphs are as informative as before was not measured.
- **The proposer was the assistant that ran the loop**, reading the failures of the tuning set; the held-out set was only scored. No optimiser framework was used.
- **The Platform's own Agent `writer-critics` was not changed on the cluster.** Every round ran a throwaway Agent `zz-opt-r<N>` made from the candidate document and deleted afterwards. The accepted document is in Git only; `task push` would roll it out.
- One model (`deepseek-v4.1-flash:cloud`), one night, one cluster.
