use crate::model::{Link, Match, Outcome, Source, Stage};
use crate::seeding::bracket_order;

pub(crate) fn wid(round: u32, position: u32) -> String {
    format!("W{round}-{position}")
}

/// Cuadro de ganadores: la eliminación simple completa, y la primera mitad de
/// la eliminación doble. Devuelve las partidas y el número de rondas.
pub(crate) fn winners(ids: &[String]) -> (Vec<Match>, u32) {
    let size = ids.len().next_power_of_two().max(2);
    let rounds = size.trailing_zeros();
    let order = bracket_order(size);
    let mut out = Vec::with_capacity(size - 1);

    for p in 0..size / 2 {
        let mut m = Match::new(wid(1, p as u32 + 1), Stage::Winners, 1, p as u32 + 1);
        for (i, slot) in m.slots.iter_mut().enumerate() {
            slot.participant = ids.get(order[2 * p + i] - 1).cloned();
        }
        out.push(m);
    }
    for r in 2..=rounds {
        let count = size >> r;
        for p in 1..=count as u32 {
            let mut m = Match::new(wid(r, p), Stage::Winners, r, p);
            for (i, slot) in m.slots.iter_mut().enumerate() {
                let from = 2 * p - 1 + i as u32;
                slot.source = Some(Source {
                    match_id: wid(r - 1, from),
                    outcome: Outcome::Winner,
                });
            }
            out.push(m);
        }
    }
    // Enlaces de avance hacia la ronda siguiente.
    let index: std::collections::HashMap<String, usize> = out
        .iter()
        .enumerate()
        .map(|(i, m)| (m.id.clone(), i))
        .collect();
    let mut links = Vec::new();
    for m in &out {
        for (slot, s) in m.slots.iter().enumerate() {
            if let Some(src) = &s.source {
                links.push((
                    index[&src.match_id],
                    Link {
                        match_id: m.id.clone(),
                        slot,
                    },
                ));
            }
        }
    }
    for (from, link) in links {
        out[from].winner_to = Some(link);
    }
    (out, rounds)
}

pub(crate) fn build(ids: &[String]) -> Vec<Match> {
    winners(ids).0
}

#[cfg(test)]
mod tests {
    use crate::{Format, MatchKind, Participant, generate};

    fn players(n: u32) -> Vec<Participant> {
        (1..=n)
            .map(|s| Participant {
                id: format!("p{s}"),
                seed: s,
            })
            .collect()
    }

    #[test]
    fn four_players() {
        let b = generate(Format::SingleElimination, &players(4))
            .unwrap_or_else(|e| unreachable!("{e}"));
        let ids: Vec<_> = b.matches.iter().map(|m| m.id.as_str()).collect();
        assert_eq!(ids, ["W1-1", "W1-2", "W2-1"]);
        assert_eq!(b.matches[0].slots[0].participant.as_deref(), Some("p1"));
        assert_eq!(b.matches[0].slots[1].participant.as_deref(), Some("p4"));
        assert_eq!(b.matches[1].slots[0].participant.as_deref(), Some("p2"));
        let to = b.matches[1]
            .winner_to
            .clone()
            .unwrap_or_else(|| unreachable!());
        assert_eq!((to.match_id.as_str(), to.slot), ("W2-1", 1));
        assert!(b.matches[2].winner_to.is_none());
    }

    #[test]
    fn byes_go_to_top_seeds_and_advance() {
        let b = generate(Format::SingleElimination, &players(3))
            .unwrap_or_else(|e| unreachable!("{e}"));
        // 1 contra el cupo vacío (4): bye; el 1 ya está en la final.
        assert_eq!(b.matches[0].kind, MatchKind::Bye);
        assert!(b.matches[0].slots[1].empty);
        assert_eq!(b.matches[2].slots[0].participant.as_deref(), Some("p1"));
        assert_eq!(b.matches[1].kind, MatchKind::Normal);
    }
}
