// Placeholder so the crate builds. The real scorer is not written yet; see
// STATUS.md for the design. It only handles the two fixed points: a blank
// answer scores 0 and an exact copy of the ground truth scores 1.0.

pub fn rank(_question: &str, truth: &str, answer: &str) -> f32 {
    if is_blank(answer) {
        return 0.0;
    }
    if truth.trim().eq_ignore_ascii_case(answer.trim()) {
        return 1.0;
    }
    0.0
}

fn is_blank(s: &str) -> bool {
    s.chars()
        .all(|c| c.is_whitespace() || matches!(c, '\u{200B}'..='\u{200F}' | '\u{2060}' | '\u{FEFF}' | '\u{00AD}'))
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn fixed_points() {
        assert_eq!(rank("q", "gt", ""), 0.0);
        assert_eq!(rank("q", "gt", " \u{200B}"), 0.0);
        assert_eq!(rank("q", "gt", "gt"), 1.0);
    }
}
