use std::collections::HashSet;

use crate::{Error, MAX_ID_LEN, Participant};

/// Valida los participantes y devuelve sus IDs en orden de semilla.
pub(crate) fn ordered_ids(
    participants: &[Participant],
    min: usize,
    max: usize,
) -> Result<Vec<String>, Error> {
    let got = participants.len();
    if got < min {
        return Err(Error::TooFew { min, got });
    }
    if got > max {
        return Err(Error::TooMany { max, got });
    }
    let mut ids = HashSet::new();
    let mut seeds = HashSet::new();
    for p in participants {
        if p.id.is_empty() || p.id.len() > MAX_ID_LEN || p.id.chars().any(char::is_control) {
            return Err(Error::InvalidId(p.id.chars().take(MAX_ID_LEN).collect()));
        }
        if !ids.insert(p.id.as_str()) {
            return Err(Error::DuplicateId(p.id.clone()));
        }
        if p.seed == 0 {
            return Err(Error::InvalidSeed);
        }
        if !seeds.insert(p.seed) {
            return Err(Error::DuplicateSeed(p.seed));
        }
    }
    let mut sorted: Vec<&Participant> = participants.iter().collect();
    sorted.sort_by_key(|p| p.seed);
    Ok(sorted.into_iter().map(|p| p.id.clone()).collect())
}

/// Orden estándar de semillas en la primera ronda para un cuadro de `size`
/// (potencia de dos): 1 contra `size`, y las dos mejores en mitades opuestas.
/// Para 8: 1-8, 4-5, 2-7, 3-6.
pub(crate) fn bracket_order(size: usize) -> Vec<usize> {
    let mut order = vec![1usize];
    while order.len() < size {
        let n = order.len() * 2 + 1;
        order = order.iter().flat_map(|&s| [s, n - s]).collect();
    }
    order
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn standard_order() {
        assert_eq!(bracket_order(2), vec![1, 2]);
        assert_eq!(bracket_order(4), vec![1, 4, 2, 3]);
        assert_eq!(bracket_order(8), vec![1, 8, 4, 5, 2, 7, 3, 6]);
    }

    #[test]
    fn validation() {
        let p = |id: &str, seed| Participant {
            id: id.into(),
            seed,
        };
        assert_eq!(
            ordered_ids(&[p("a", 1)], 2, 8),
            Err(Error::TooFew { min: 2, got: 1 })
        );
        assert_eq!(
            ordered_ids(&[p("a", 1), p("a", 2)], 2, 8),
            Err(Error::DuplicateId("a".into()))
        );
        assert_eq!(
            ordered_ids(&[p("a", 1), p("b", 1)], 2, 8),
            Err(Error::DuplicateSeed(1))
        );
        assert_eq!(
            ordered_ids(&[p("a", 0), p("b", 1)], 2, 8),
            Err(Error::InvalidSeed)
        );
        assert!(matches!(
            ordered_ids(&[p("", 1), p("b", 2)], 2, 8),
            Err(Error::InvalidId(_))
        ));
        assert!(matches!(
            ordered_ids(&[p("a\n", 1), p("b", 2)], 2, 8),
            Err(Error::InvalidId(_))
        ));
        assert_eq!(
            ordered_ids(&[p("b", 7), p("a", 3)], 2, 8),
            Ok(vec!["a".to_string(), "b".to_string()])
        );
    }
}
