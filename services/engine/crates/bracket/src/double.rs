use std::collections::HashMap;

use crate::model::{Link, Match, Outcome, Source, Stage};
use crate::single::{wid, winners};

fn lid(round: u32, position: u32) -> String {
    format!("L{round}-{position}")
}

const GRAND_FINAL: &str = "GF";

/// Eliminación doble con una sola gran final (sin reinicio si la gana quien
/// viene del cuadro de perdedores; ver docs/adr/0002).
///
/// Cuadro de perdedores para un cuadro de `2^k`: `2(k-1)` rondas. Las rondas
/// impares (desde la 3) enfrentan ganadores del cuadro de perdedores entre sí;
/// las pares reciben a los que pierden en el cuadro de ganadores, cruzados para
/// evitar revanchas inmediatas.
pub(crate) fn build(ids: &[String]) -> Vec<Match> {
    let (mut out, k) = winners(ids);
    let size = 1u32 << k;
    let lb_rounds = 2 * (k - 1);

    for j in 1..=lb_rounds {
        let count = if j == 1 {
            size / 4
        } else if j % 2 == 0 {
            size >> (j / 2 + 1)
        } else {
            size >> ((j - 1) / 2 + 2)
        };
        for p in 1..=count {
            let mut m = Match::new(lid(j, p), Stage::Losers, j, p);
            let sources = if j == 1 {
                [
                    (wid(1, 2 * p - 1), Outcome::Loser),
                    (wid(1, 2 * p), Outcome::Loser),
                ]
            } else if j % 2 == 0 {
                let w = j / 2 + 1;
                let q = if (j / 2) % 2 == 1 { count - p + 1 } else { p };
                [
                    (lid(j - 1, p), Outcome::Winner),
                    (wid(w, q), Outcome::Loser),
                ]
            } else {
                [
                    (lid(j - 1, 2 * p - 1), Outcome::Winner),
                    (lid(j - 1, 2 * p), Outcome::Winner),
                ]
            };
            for (slot, (match_id, outcome)) in m.slots.iter_mut().zip(sources) {
                slot.source = Some(Source { match_id, outcome });
            }
            out.push(m);
        }
    }

    let mut gf = Match::new(GRAND_FINAL.to_string(), Stage::GrandFinal, 1, 1);
    gf.slots[0].source = Some(Source {
        match_id: wid(k, 1),
        outcome: Outcome::Winner,
    });
    gf.slots[1].source = Some(Source {
        match_id: lid(lb_rounds, 1),
        outcome: Outcome::Winner,
    });
    out.push(gf);

    // Enlaces de avance desde cada origen.
    let index: HashMap<String, usize> = out
        .iter()
        .enumerate()
        .map(|(i, m)| (m.id.clone(), i))
        .collect();
    let mut links = Vec::new();
    for m in out.iter().filter(|m| m.stage != Stage::Winners) {
        for (slot, s) in m.slots.iter().enumerate() {
            if let Some(src) = &s.source {
                links.push((
                    index[&src.match_id],
                    src.outcome,
                    Link {
                        match_id: m.id.clone(),
                        slot,
                    },
                ));
            }
        }
    }
    for (from, outcome, link) in links {
        match outcome {
            Outcome::Winner => out[from].winner_to = Some(link),
            Outcome::Loser => out[from].loser_to = Some(link),
        }
    }
    out
}

#[cfg(test)]
mod tests {
    use crate::{Format, MatchKind, Participant, Stage, generate};

    fn players(n: u32) -> Vec<Participant> {
        (1..=n)
            .map(|s| Participant {
                id: format!("p{s}"),
                seed: s,
            })
            .collect()
    }

    #[test]
    fn eight_players_shape() {
        let b = generate(Format::DoubleElimination, &players(8))
            .unwrap_or_else(|e| unreachable!("{e}"));
        let count = |st: Stage| b.matches.iter().filter(|m| m.stage == st).count();
        assert_eq!(count(Stage::Winners), 7);
        assert_eq!(count(Stage::Losers), 6); // 2 + 2 + 1 + 1
        assert_eq!(count(Stage::GrandFinal), 1);
        assert!(b.matches.iter().all(|m| m.kind == MatchKind::Normal));
        // Todo perdedor del cuadro de ganadores tiene a dónde ir.
        assert!(
            b.matches
                .iter()
                .filter(|m| m.stage == Stage::Winners)
                .all(|m| m.loser_to.is_some())
        );
    }

    #[test]
    fn three_players_have_byes_in_both_brackets() {
        let b = generate(Format::DoubleElimination, &players(3))
            .unwrap_or_else(|e| unreachable!("{e}"));
        let kind = |id: &str| b.matches.iter().find(|m| m.id == id).map(|m| m.kind);
        assert_eq!(kind("W1-1"), Some(MatchKind::Bye)); // semilla 1 sin rival
        assert_eq!(kind("L1-1"), Some(MatchKind::Bye)); // del bye no sale perdedor
        assert_eq!(kind("GF"), Some(MatchKind::Normal));
    }
}
