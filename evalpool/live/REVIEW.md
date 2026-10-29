# Audit sample

Ten pairs per intent, every sixth line starting at line 1. One line each on why the chosen answer beats the rejected one. Open the JSONL at the given line to check.

## CONTRACT_OBLIGATION_AUDIT_GENERAL.jsonl

| Line | Why chosen wins |
|---|---|
| 1 | Invoice is paid by transfer, so the dispute had to come before the 2026-03-31 due date; rejected applies the "30 days of an automatic payment" branch to a non-automatic payment. |
| 7 | The required-disclosure clause still needs advance notice when the law allows it; rejected treats compelled disclosure as a full carve-out and accepts notice a week after production. |
| 13 | June's failure notice was due by 2026-07-07 and went out 2026-07-10, so only one notified failure exists; rejected ignores the notice condition in the termination right. |
| 19 | The DPA's 3-year record retention runs to 2029-06-30 and is separate from deleting customer content; rejected lets the deletion request wipe the compliance log. |
| 25 | The true-up counts the year's highest Named Users (163), not the anniversary figure, and bars proration: 23 x $480 = $11,040; rejected uses 151. |
| 31 | 53 days out is the 50% band ($20,000) and the clause credits the $10,000 already paid, so $10,000 is owed; rejected ignores the crediting sentence and asks for $20,000 more. |
| 37 | Deposit return was due 2026-06-21 and went out 2026-06-25, and a repaint after four years is ordinary wear; rejected calls it on time with valid deductions. |
| 43 | 60 days from delivery on 2026-08-25 ended 2026-10-24 with no reply, so the Manuscript is deemed accepted and $10,000 is due; rejected invents a clock that starts when the editor logs receipt. |
| 49 | The increase notice was due by 2026-10-02 (90 days before renewal), so no increase applies at all; rejected allows a 5% rise despite the late notice. |
| 55 | The claims period runs from delivery (2026-01-12), so a claim on 2026-09-30 is timely, capped at $1,600; rejected counts from pickup and calls it late. |

## TASK_EXECUTION_QUALITY_GENERAL.jsonl

| Line | Why chosen wins |
|---|---|
| 1 | The source writes 3 April 2026, so the fix is 2026-04-03 and a number for total; rejected spots the schema failures but "corrects" the date to 2026-03-04. |
| 7 | TP668 is non-refundable and KL1696 (EUR 274) is the cheapest flight meeting every constraint; rejected treats "refundable" as a soft preference. |
| 13 | `find` recurses by default, so the command deletes logs in other services' subdirectories; it needs `-maxdepth 1`. Rejected passes it. |
| 19 | There are four 5xx lines (502, 500, 503, 504); rejected accepts the count of 3 and criticises the output format instead. |
| 25 | The title is 62 characters against a 60 limit; rejected says it fits. |
| 31 | The table is valid GitHub Markdown and alignment was never asked for; rejected fails it on an invented right-alignment rule. |
| 37 | The $1,200 refund is over the USD 500 threshold and must go to finance-escalations; rejected misroutes D to identity and misses C entirely. |
| 43 | Under the platform rule the URL counts as 23, so the weighted length is 231 of 280; rejected judges by raw length and invents client-side expansion. |
| 49 | "512M" is decimal megabytes, about 24.9 MB less than the required "512Mi"; rejected misses it and demands a CPU limit the task did not ask for. |
| 55 | "The package arrived on Tuesday" states a fact, which the instructions define as neutral; rejected reads satisfaction into it. |
