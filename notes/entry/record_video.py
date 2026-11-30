"""Record the demo video in one browser page.
Terminal shots replay output captured from real runs (s2.txt, s3.txt, s5a.txt, s5b.txt).

  python3 rec.py             captions on screen, no sound
  python3 rec.py sentences   print the narration as a JSON list, one sentence per item
  python3 rec.py voice       no captions; each sentence waits for its audio (audio/durs.json)
                             and its start time is written to audio/starts.json for the mix
"""
import json
import re
import sys
import time

MODE = sys.argv[1] if len(sys.argv) > 1 else "captions"
SENT, STARTS, T0 = [], [], 0.0
DURS = json.load(open("audio/durs.json")) if MODE == "voice" else []

W, H = 1280, 720
REPO = "https://github.com/joeljose/telegraph-evalpool"
ADDR = "0xeD75d715Aa9CF3aB85bC40D110207cFe4D5f1E92"

CAP_JS = """t=>{let d=document.getElementById('__cap');if(!d){d=document.createElement('div');d.id='__cap';
Object.assign(d.style,{position:'fixed',left:'0',right:'0',bottom:'0',zIndex:2147483647,background:'rgba(0,0,0,.9)',
color:'#fff',font:'600 23px/1.35 system-ui,sans-serif',padding:'14px 70px',textAlign:'center',minHeight:'64px',boxSizing:'border-box'});
document.documentElement.appendChild(d)}d.textContent=t}"""

TERM = ("<body style='margin:0;background:#111;color:#ddd'><pre id=t style='font:15px/1.45 monospace;"
        "white-space:pre-wrap;word-break:break-all;padding:18px 24px 130px;margin:0'></pre></body>")
TYPE_JS = """async ([c,o])=>{const t=document.getElementById('t');const s=ms=>new Promise(r=>setTimeout(r,ms));
t.textContent+='$ ';for(const ch of c){t.textContent+=ch;await s(c.length>120?6:22)}await s(500);t.textContent+='\\n';
for(const l of o.replace(/\\n$/,'').split('\\n')){t.textContent+=l+'\\n';await s(45)}}"""


def say(page, text, actions=()):
    """Show the text one sentence at a time. actions[i] runs when sentence i appears."""
    for i, s in enumerate(re.split(r"(?<=[.?!])\s+", text.strip())):
        SENT.append(s)
        if MODE == "sentences":
            continue
        if MODE == "voice":
            STARTS.append(time.monotonic() - T0)
            wait = DURS[len(SENT) - 1] + 0.45
        else:
            page.evaluate(CAP_JS, s)
            wait = max(2.4, len(s.split()) / 2.6)
        if i < len(actions) and actions[i]:
            actions[i]()
        page.wait_for_timeout(int(wait * 1000))


def term(page, cmd, out, fresh=True):
    if fresh:
        page.set_content(TERM)
    page.evaluate(TYPE_JS, [cmd, out])


def scroll(page, y):
    return lambda: page.evaluate("y=>window.scrollBy({top:y,behavior:'smooth'})", y)


def to(page, js):
    return lambda: page.evaluate("()=>{const e=%s;if(e)e.scrollIntoView({behavior:'smooth',block:'start'})}" % js)


def heading(text):
    return "[...document.querySelectorAll('h1,h2,h3')].find(h=>h.textContent.includes(%r))" % text


def out(name):
    return open(name, encoding="utf-8").read()


class Dummy:  # stands in for the page when only the sentences are wanted
    def __getattr__(self, name):
        return lambda *a, **k: []


def run(page):

    # Shot 1
    page.goto(REPO, wait_until="load")
    page.evaluate("()=>{const e=document.querySelector('article');if(e)e.scrollIntoView({block:'start'})}")
    say(page, ("I'm Joel. " if MODE == "captions" else "") + "This is my Evaluator entry for Telegraph Hackathon Season Two. Telegraph ranks miners by "
        "how good their answers are, and for judgment intents that ranking comes from a scoring adapter. An adapter "
        "is only as good as the examples it learns from and is tested on. I built those examples: 577 preference "
        "pairs and 7 truth sources, across eight intents. They are all live on the testnet.",
        [None, None, scroll(page, 180), scroll(page, 200), scroll(page, 120)][MODE != "captions":])

    # Shot 2
    term(page, "head -1 evalpool/out/WEATHER_FORECAST_VERIFY_GENERAL.jsonl | python3 -m json.tool --no-ensure-ascii",
         out("s2.txt"))
    say(page, "One row is a question, a better answer and a worse answer. This one asks whether a forecast held. "
        "The facts come from Open-Meteo's forecast and the ERA5 record for that day. Look at the two answers: same "
        "length, same style, and they differ in one fact. That is on purpose. If the better answer were just longer "
        "or more confident, an adapter would learn that, and not the task.")

    # Shot 3
    term(page, "toolchain/run python3 -I evalpool/live/check.py evalpool/live/TASK_EXECUTION_QUALITY_GENERAL.jsonl",
         out("s3.txt"))
    say(page, "Every file goes through this checker before upload. It applies the node's own limits, then it tries "
        "to cheat: it picks the better answer without reading the question, using length, hedge words, numbers, "
        "and a small word-count model. Here they all sit near fifty percent, which is chance. Above sixty-five "
        "percent the file fails. My first two files failed at about eighty percent, and I rewrote all 120 pairs.")

    # Shot 4: the review app. Nothing is saved (Pass and Fail are not clicked).
    page.goto("http://localhost:8765", wait_until="load")
    page.wait_for_selector("#list div[data-k]")
    page.click("#list div[data-k]")
    right = page.evaluate("()=>flip(rows.find(x=>x.key===cur))?'B':'A'")

    def reveal():
        page.wait_for_timeout(3500)
        page.click("text=Show answers")

    def pick():
        page.wait_for_timeout(4000)
        page.click(f"button:has-text('{right}'):near(:text('Which is right?'))")
        page.wait_for_timeout(1500)
        page.evaluate("()=>window.scrollBy({top:400,behavior:'smooth'})")
        for c in page.query_selector_all("label.chk input")[:3]:
            page.wait_for_timeout(500)
            c.check()

    say(page, "I also read every pair myself. This small app shows the question first, then the two answers with "
        "no label, so I have to pick before I see which one is marked better. One honest limit: an early save bug "
        "means the per-row record of my first pass was not kept.", [reveal, pick])

    # Shot 5
    term(page, "evalpool/upload evalpool/live/TASK_EXECUTION_QUALITY_GENERAL.jsonl", out("s5a.txt"))
    page.evaluate("()=>window.scrollTo(0,document.body.scrollHeight)")
    say(page, "Upload signs the file with a testnet key inside a container and posts it to the node. This is a dry "
        "run, so nothing is sent.")
    term(page, 'curl -s "https://devnode.telegraphprotocol.com/api/evalpool/submissions/mine?submitter=' + ADDR +
         '&intent_id=WEATHER_FORECAST_VERIFY_GENERAL" | python3 -c "import json,sys,collections; '
         "d=json.load(sys.stdin); print(d['count'], collections.Counter(r['status'] for r in d['rows']))\"",
         out("s5b.txt"))
    say(page, "And this is the node's own record for my address on weather: 89 rows, all eligible. Across the "
        "eight intents it is 584 rows, none rejected.")

    # Shot 6
    for attempt in range(4):  # GitHub sometimes serves the page without the rendered file
        page.goto(REPO + "/blob/main/evalpool/improve/RESULTS.md", wait_until="load")
        if page.query_selector("article table") or MODE == "sentences":
            break
        page.wait_for_timeout(3000)
    to(page, heading("Results"))()
    say(page, "Does this material teach anything? I took Telegraph's own adapter kit, unchanged, trained it on "
        "part of my pairs and scored it on pairs it had never seen. Untrained it picks the better answer 53 percent "
        "of the time. Trained, 67 percent with the default settings and about 72 with longer training. Limits: "
        "this is my own data on both sides, one seed, and liquidity barely moves. It is a sign, not the network's "
        "hidden test.", [None, None, None, to(page, heading("Longer training")), to(page, heading("Limits"))])

    # Shot 7
    page.goto(REPO, wait_until="load")
    page.wait_for_selector("article")
    to(page, heading("Tutorial: add your own material"))()
    say(page, "Everything runs in Docker. The README has a four-step tutorial for adding your own material, from a "
        "throwaway key to eligible rows. One invited tester ran it and found four problems, which are fixed. I did "
        "not register an adapter, and the delivery-window pool still needs four more contributors. The repo is "
        "linked below. Thanks.", [None, scroll(page, 350), scroll(page, 350), scroll(page, 350)])



if MODE == "sentences":
    run(Dummy())
    json.dump(SENT, sys.stdout)
    sys.exit()

from playwright.sync_api import sync_playwright  # noqa: E402

with sync_playwright() as p:
    b = p.chromium.launch()
    ctx = b.new_context(viewport={"width": W, "height": H}, record_video_dir="out",
                        record_video_size={"width": W, "height": H})
    page = ctx.new_page()
    T0 = time.monotonic()
    run(page)
    ctx.close()
    b.close()
if MODE == "voice":
    json.dump(STARTS, open("audio/starts.json", "w"))
