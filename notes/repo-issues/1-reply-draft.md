Reply to https://github.com/joeljose/telegraph-evalpool/issues/1, posted 2026-11-12 when the issue was closed.

---

Thanks, all four were real. Fixed in the commit that closes this:

- `evalpool/live/review/run` now adds `-it` only when it has a terminal, the same check `toolchain/run` uses. Started with no terminal, it serves on port 8765.
- The README now says `newkey` and `upload` pull the Foundry image (about 870 MB) the first time.
- New pairs always go in `evalpool/live/<INTENT>.jsonl`, for every topic. `evalpool/out/` is generated from `bench/` by `evalpool/convert.py`, which is why the upload script treats it as one set per intent. The README says so now.
- The 5-contributor note now points at `eligible_submitters` in the status reply.

One thing I could not check from your run: a fresh setup with neither image on the machine. I timed the toolchain build from scratch on mine (a few minutes), but not the Foundry pull.
