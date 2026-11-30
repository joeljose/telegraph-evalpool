Demo video script, about 3 minutes 30 seconds. Screen recording with voice. The rules ask for the real input, the result, and the Telegraph integration, in 2 to 5 minutes.

Before recording: open a terminal in the repo root with a large font, open the README on GitHub in a browser tab, and run each command once so Docker images are warm. Start the review app in a second terminal (`evalpool/live/review/run`) and open http://localhost:8765 in another tab.

Never show `.env` on screen.

---

## Shot 1. What this is (25 s)

Screen: the README on GitHub, top of the page.

Say:
"I'm Joel. This is my Evaluator entry for Telegraph Hackathon Season Two. Telegraph ranks miners by how good their answers are, and for judgment intents that ranking comes from a scoring adapter. An adapter is only as good as the examples it learns from and is tested on. I built those examples: 577 preference pairs and 7 truth sources, across eight intents. They are all live on the testnet."

## Shot 2. The real input (35 s)

Screen: terminal.

```bash
head -1 evalpool/out/WEATHER_FORECAST_VERIFY_GENERAL.jsonl | python3 -m json.tool --no-ensure-ascii
```

Say:
"One row is a question, a better answer and a worse answer. This one asks whether a forecast held. The facts come from Open-Meteo's forecast and the ERA5 record for that day. Look at the two answers: same length, same style, and they differ in one fact. That is on purpose. If the better answer were just longer or more confident, an adapter would learn that, and not the task."

## Shot 3. The check (35 s)

Screen: terminal.

```bash
toolchain/run python3 -I evalpool/live/check.py evalpool/live/TASK_EXECUTION_QUALITY_GENERAL.jsonl
```

Say:
"Every file goes through this checker before upload. It applies the node's own limits, then it tries to cheat: it picks the better answer without reading the question, using length, hedge words, numbers, and a small word-count model. Here they all sit near fifty percent, which is chance. Above sixty-five percent the file fails. My first two files failed at about eighty percent, and I rewrote all 120 pairs."

## Shot 4. The human review (25 s)

Screen: the review app in the browser. Show one row: the question alone, then pick A or B, then the reveal and the checklist.

Say:
"I also read every pair myself. This small app shows the question first, then the two answers with no label, so I have to pick before I see which one is marked better. One honest limit: an early save bug means the per-row record of my first pass was not kept."

## Shot 5. The Telegraph integration (35 s)

Screen: terminal.

```bash
evalpool/upload evalpool/live/TASK_EXECUTION_QUALITY_GENERAL.jsonl
```

Say:
"Upload signs the file with a testnet key inside a container and posts it to the node. This is a dry run, so nothing is sent."

Then:

```bash
curl -s "https://devnode.telegraphprotocol.com/api/evalpool/submissions/mine?submitter=0xeD75d715Aa9CF3aB85bC40D110207cFe4D5f1E92&intent_id=WEATHER_FORECAST_VERIFY_GENERAL" | python3 -c "import json,sys,collections; d=json.load(sys.stdin); print(d['count'], collections.Counter(r['status'] for r in d['rows']))"
```

Say:
"And this is the node's own record for my address on weather: 89 rows, all eligible. Across the eight intents it is 584 rows, none rejected."

## Shot 6. Does it work (35 s)

Screen: `evalpool/improve/RESULTS.md` on GitHub, the first results table, then scroll to the longer-training table.

Say:
"Does this material teach anything? I took Telegraph's own adapter kit, unchanged, trained it on part of my pairs and scored it on pairs it had never seen. Untrained it picks the better answer 53 percent of the time. Trained, 67 percent with the default settings and about 72 with longer training. Limits: this is my own data on both sides, one seed, and liquidity barely moves. It is a sign, not the network's hidden test."

## Shot 7. Try it (20 s)

Screen: the README tutorial section.

Say:
"Everything runs in Docker. The README has a four-step tutorial for adding your own material, from a throwaway key to eligible rows. One invited tester ran it and found four problems, which are fixed. I did not register an adapter, and the delivery-window pool still needs four more contributors. The repo is linked below. Thanks."

---

Notes for the upload: title "Telegraph evaluation material: Season II Evaluator entry". In the description, state that this is a hackathon entry for a prize contest, and link the repo.
