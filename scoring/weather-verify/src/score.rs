// Placeholder so the crate builds. The real scorer is not written yet; see
// STATUS.md for the design. Do not gate or register this module as it stands.

pub fn rank(_question: &str, truth: &str, answer: &str) -> f32 {
    if answer.trim().is_empty() {
        return 0.0;
    }
    if answer.trim() == truth.trim() {
        return 1.0;
    }
    0.0
}
