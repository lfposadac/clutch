use crate::model::{Match, Stage};

/// Todos contra todos por el método del círculo: cada pareja se enfrenta una
/// vez y nadie juega dos veces en la misma ronda. Con un número impar, cada
/// ronda descansa una persona.
pub(crate) fn build(ids: &[String]) -> Vec<Match> {
    let mut ring: Vec<Option<&String>> = ids.iter().map(Some).collect();
    if ring.len() % 2 == 1 {
        ring.push(None);
    }
    let n = ring.len();
    let mut out = Vec::with_capacity(n * (n - 1) / 2);
    for r in 1..n as u32 {
        let mut position = 0;
        for i in 0..n / 2 {
            if let (Some(a), Some(b)) = (ring[i], ring[n - 1 - i]) {
                position += 1;
                let mut m = Match::new(format!("R{r}-{position}"), Stage::League, r, position);
                m.slots[0].participant = Some(a.clone());
                m.slots[1].participant = Some(b.clone());
                out.push(m);
            }
        }
        // Rota todos menos el primero.
        ring[1..].rotate_right(1);
    }
    out
}

#[cfg(test)]
mod tests {
    use crate::{Format, Participant, generate};

    #[test]
    fn five_players() {
        let ps: Vec<_> = (1..=5)
            .map(|s| Participant {
                id: format!("p{s}"),
                seed: s,
            })
            .collect();
        let b = generate(Format::RoundRobin, &ps).unwrap_or_else(|e| unreachable!("{e}"));
        assert_eq!(b.matches.len(), 10);
        assert_eq!(b.matches.iter().map(|m| m.round).max(), Some(5));
    }
}
