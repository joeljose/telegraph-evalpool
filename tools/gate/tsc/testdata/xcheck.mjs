// xcheck.mjs - independent reference host for the Telegraph scoring ABI.
//
// It shares no code with tsc: plain WebAssembly.instantiate with an empty
// import object, the module's own alloc, a direct write into the exported
// memory, then rank_answer. tsc's differential test drives this script and
// asserts the two implementations agree to f32 precision, so that a bug in
// tsc's wazero bridge cannot pass unnoticed.
//
// usage: node xcheck.mjs <job.json>
// job:   {"module": "<path>", "probes": [{"question","ground_truth","answer"}]}
// out:   {"scores": [<number|null>], "errors": [<string|null>]}
import { readFileSync } from 'node:fs';

const job = JSON.parse(readFileSync(process.argv[2], 'utf8'));
const bytes = readFileSync(job.module);
const { instance } = await WebAssembly.instantiate(bytes, {});
const { alloc, rank_answer, memory } = instance.exports;
const enc = new TextEncoder();

function put(s) {
  const b = enc.encode(s);
  const p = alloc(b.length);
  if (b.length > 0) new Uint8Array(memory.buffer, p, b.length).set(b);
  return [p, b.length];
}

const scores = [];
const errors = [];
for (const probe of job.probes) {
  try {
    const [qp, ql] = put(probe.question);
    const [gp, gl] = put(probe.ground_truth);
    const [mp, ml] = put(probe.answer);
    scores.push(rank_answer(qp, ql, gp, gl, mp, ml));
    errors.push(null);
  } catch (e) {
    scores.push(null);
    errors.push(String(e && e.message ? e.message : e));
  }
}
process.stdout.write(JSON.stringify({ scores, errors }));
