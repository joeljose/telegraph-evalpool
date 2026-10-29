fn main() {
    let raw = std::fs::read_to_string(std::env::args().nth(1).unwrap()).unwrap();
    for rec in raw.split('\x1e').filter(|r| !r.is_empty()) {
        let f: Vec<&str> = rec.split('\x1f').collect();
        eprintln!("== {}", f[0]);
        let s = crypto_transfer::score::rank(f[1], f[2], f[3]);
        eprintln!("  score {s:.3}");
    }
}
