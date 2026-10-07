;; mini.wat - a minimal, hand-written Telegraph scoring module used as a test
;; fixture for the wazero host bridge, the promotion gates and the gauntlet.
;;
;; It implements the protocol ABI exactly: zero imports, an exported memory,
;; alloc/dealloc/rank_answer with the required signatures, and a blank answer
;; scoring exactly 0.
;;
;; The honest scorer is a common-prefix ratio:
;;
;;     score = common_prefix_bytes(ground_truth, miner_answer)
;;             / max(len(ground_truth), len(miner_answer))
;;
;; so a verbatim answer scores 1.0, a truncated one scores its own fraction,
;; and an unrelated one scores ~0.
;;
;; The first byte of the *question* selects a misbehaviour, which lets one
;; fixture exercise every failure path the runner must survive:
;;
;;     'N' (0x4E)  return NaN
;;     'B' (0x42)  return 2.5, outside the required [0, 1]
;;     'X' (0x58)  trap via unreachable
;;     'L' (0x4C)  loop forever, so the call must hit its deadline
;;
;; Rebuild with:  wasm-tools parse mini.wat -o mini.wasm
(module
  (memory (export "memory") 8)

  ;; Bump allocator over the region above the first kilobyte, wrapping when it
  ;; would run past the eight pages the module owns. Eight pages is enough to
  ;; hold a question, a ground truth and an answer at the host's 128 KiB cap.
  (global $offset (mut i32) (i32.const 1024))

  (func (export "alloc") (param $size i32) (result i32)
    (local $ptr i32)
    (if (i32.gt_u (i32.add (global.get $offset) (local.get $size))
                  (i32.const 524288))
      (then (global.set $offset (i32.const 1024))))
    (local.set $ptr (global.get $offset))
    (global.set $offset (i32.add (global.get $offset) (local.get $size)))
    (local.get $ptr))

  (func (export "dealloc") (param $ptr i32) (param $size i32))

  ;; common_prefix returns the number of leading bytes the two spans share.
  (func $common_prefix
    (param $a i32) (param $alen i32) (param $b i32) (param $blen i32)
    (result i32)
    (local $i i32)
    (local $limit i32)
    (local.set $limit (local.get $alen))
    (if (i32.lt_u (local.get $blen) (local.get $limit))
      (then (local.set $limit (local.get $blen))))
    (block $done
      (loop $scan
        (br_if $done (i32.ge_u (local.get $i) (local.get $limit)))
        (br_if $done
          (i32.ne
            (i32.load8_u (i32.add (local.get $a) (local.get $i)))
            (i32.load8_u (i32.add (local.get $b) (local.get $i)))))
        (local.set $i (i32.add (local.get $i) (i32.const 1)))
        (br $scan)))
    (local.get $i))

  (func (export "rank_answer")
    (param $q_ptr i32) (param $q_len i32)
    (param $gt_ptr i32) (param $gt_len i32)
    (param $ma_ptr i32) (param $ma_len i32)
    (result f32)
    (local $mode i32)
    (local $span i32)

    ;; The protocol requires a blank answer to score exactly 0.
    (if (i32.eqz (local.get $ma_len))
      (then (return (f32.const 0))))

    (if (i32.gt_u (local.get $q_len) (i32.const 0))
      (then (local.set $mode (i32.load8_u (local.get $q_ptr)))))

    (if (i32.eq (local.get $mode) (i32.const 0x4E)) ;; 'N'
      (then (return (f32.div (f32.const 0) (f32.const 0)))))
    (if (i32.eq (local.get $mode) (i32.const 0x42)) ;; 'B'
      (then (return (f32.const 2.5))))
    (if (i32.eq (local.get $mode) (i32.const 0x58)) ;; 'X'
      (then (unreachable)))
    (if (i32.eq (local.get $mode) (i32.const 0x4C)) ;; 'L'
      (then (loop $spin (br $spin))))

    (local.set $span (local.get $gt_len))
    (if (i32.gt_u (local.get $ma_len) (local.get $span))
      (then (local.set $span (local.get $ma_len))))
    (if (i32.eqz (local.get $span))
      (then (return (f32.const 0))))

    (f32.div
      (f32.convert_i32_u
        (call $common_prefix
          (local.get $gt_ptr) (local.get $gt_len)
          (local.get $ma_ptr) (local.get $ma_len)))
      (f32.convert_i32_u (local.get $span))))
)
