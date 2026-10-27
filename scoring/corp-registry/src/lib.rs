// Telegraph scoring module for CORPORATE_REGISTRY_LOOKUP.
// The scoring logic is in score.rs and builds natively for `cargo test`.
// The wasm32 build adds the host ABI: memory, alloc, dealloc, rank_answer.
#![cfg_attr(target_arch = "wasm32", no_std)]

extern crate alloc;

pub mod score;

#[cfg(target_arch = "wasm32")]
mod wasm {
    use core::alloc::{GlobalAlloc, Layout};

    // Two static regions, both inside the module's initial memory, so the
    // host never needs to grow memory. IO holds the three strings the host
    // writes before each call. SCRATCH is reset at the start of every call.
    const IO_SIZE: usize = 1 << 20;
    const SCRATCH_SIZE: usize = 24 << 20;

    #[repr(align(16))]
    struct Region<const N: usize>([u8; N]);

    static mut IO: Region<IO_SIZE> = Region([0; IO_SIZE]);
    static mut IO_TOP: usize = 0;
    static mut SCRATCH: Region<SCRATCH_SIZE> = Region([0; SCRATCH_SIZE]);
    static mut SCRATCH_TOP: usize = 0;

    struct Arena;

    unsafe impl GlobalAlloc for Arena {
        unsafe fn alloc(&self, l: Layout) -> *mut u8 {
            let start = (SCRATCH_TOP + l.align() - 1) & !(l.align() - 1);
            if start + l.size() > SCRATCH_SIZE {
                return core::ptr::null_mut();
            }
            SCRATCH_TOP = start + l.size();
            core::ptr::addr_of_mut!(SCRATCH.0).cast::<u8>().add(start)
        }
        unsafe fn dealloc(&self, _p: *mut u8, _l: Layout) {}
    }

    #[global_allocator]
    static A: Arena = Arena;

    #[panic_handler]
    fn panic(_: &core::panic::PanicInfo) -> ! {
        core::arch::wasm32::unreachable()
    }

    #[no_mangle]
    pub unsafe extern "C" fn alloc(size: i32) -> i32 {
        let size = (size.max(0) as usize).min(IO_SIZE);
        let mut start = (IO_TOP + 7) & !7;
        if start + size > IO_SIZE {
            start = 0;
        }
        IO_TOP = start + size;
        core::ptr::addr_of_mut!(IO.0).cast::<u8>().add(start) as i32
    }

    #[no_mangle]
    pub unsafe extern "C" fn dealloc(_ptr: i32, _size: i32) {}

    unsafe fn text<'a>(ptr: i32, len: i32) -> &'a str {
        if ptr <= 0 || len <= 0 {
            return "";
        }
        let b = core::slice::from_raw_parts(ptr as *const u8, len as usize);
        match core::str::from_utf8(b) {
            Ok(s) => s,
            Err(e) => core::str::from_utf8_unchecked(&b[..e.valid_up_to()]),
        }
    }

    #[no_mangle]
    pub unsafe extern "C" fn rank_answer(
        q_ptr: i32,
        q_len: i32,
        gt_ptr: i32,
        gt_len: i32,
        a_ptr: i32,
        a_len: i32,
    ) -> f32 {
        SCRATCH_TOP = 0;
        let s = crate::score::rank(text(q_ptr, q_len), text(gt_ptr, gt_len), text(a_ptr, a_len));
        SCRATCH_TOP = 0;
        s
    }
}
