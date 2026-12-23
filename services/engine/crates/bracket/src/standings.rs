use std::cmp::Ordering;
use std::collections::HashMap;

use crate::model::{GameResult, Participant, StandingRow};
use crate::{Error, MAX_ROUND_ROBIN, seeding};

const WIN: u32 = 3;
const DRAW: u32 = 1;

/// Tabla de una liga. Orden: puntos (3 por victoria, 1 por empate), diferencia
/// de marcador, marcador a favor, enfrentamiento directo si empatan exactamente
/// dos, y por último la semilla.
pub fn standings(
    participants: &[Participant],
    results: &[GameResult],
) -> Result<Vec<StandingRow>, Error> {
    let ids = seeding::ordered_ids(participants, 2, MAX_ROUND_ROBIN)?;
    let seed: HashMap<&str, usize> = ids
        .iter()
        .enumerate()
        .map(|(i, id)| (id.as_str(), i))
        .collect();
    let mut rows: HashMap<&str, StandingRow> = ids
        .iter()
        .map(|id| {
            (
                id.as_str(),
                StandingRow {
                    rank: 0,
                    participant: id.clone(),
                    played: 0,
                    wins: 0,
                    draws: 0,
                    losses: 0,
                    points: 0,
                    score_for: 0,
                    score_against: 0,
                    score_diff: 0,
                },
            )
        })
        .collect();
    // Diferencia del enfrentamiento directo, desde el punto de vista del primero.
    let mut h2h: HashMap<(&str, &str), i64> = HashMap::new();

    for r in results {
        for id in [&r.a, &r.b] {
            if !seed.contains_key(id.as_str()) {
                return Err(Error::UnknownParticipant(id.clone()));
            }
        }
        if r.a == r.b {
            return Err(Error::SelfMatch(r.a.clone()));
        }
        for (me, other, mine, theirs) in [
            (&r.a, &r.b, r.score_a, r.score_b),
            (&r.b, &r.a, r.score_b, r.score_a),
        ] {
            if let Some(row) = rows.get_mut(me.as_str()) {
                row.played += 1;
                row.score_for += u64::from(mine);
                row.score_against += u64::from(theirs);
                match mine.cmp(&theirs) {
                    Ordering::Greater => {
                        row.wins += 1;
                        row.points += WIN;
                    }
                    Ordering::Equal => {
                        row.draws += 1;
                        row.points += DRAW;
                    }
                    Ordering::Less => row.losses += 1,
                }
            }
            *h2h.entry((me.as_str(), other.as_str())).or_default() +=
                i64::from(mine) - i64::from(theirs);
        }
    }

    let mut table: Vec<StandingRow> = rows.into_values().collect();
    for row in &mut table {
        row.score_diff = row.score_for as i64 - row.score_against as i64;
    }
    let key = |r: &StandingRow| (r.points, r.score_diff, r.score_for);
    table.sort_by(|a, b| {
        key(b)
            .cmp(&key(a))
            .then(seed[a.participant.as_str()].cmp(&seed[b.participant.as_str()]))
    });

    // Enfrentamiento directo: solo cuando exactamente dos empatan en todo lo anterior.
    let mut i = 0;
    while i < table.len() {
        let mut j = i + 1;
        while j < table.len() && key(&table[j]) == key(&table[i]) {
            j += 1;
        }
        if j - i == 2 {
            let (a, b) = (
                table[i].participant.as_str(),
                table[i + 1].participant.as_str(),
            );
            if h2h.get(&(b, a)).copied().unwrap_or(0) > h2h.get(&(a, b)).copied().unwrap_or(0) {
                table.swap(i, i + 1);
            }
        }
        i = j;
    }
    for (n, row) in table.iter_mut().enumerate() {
        row.rank = n as u32 + 1;
    }
    Ok(table)
}

#[cfg(test)]
mod tests {
    use super::*;

    fn p(id: &str, seed: u32) -> Participant {
        Participant {
            id: id.into(),
            seed,
        }
    }
    fn g(a: &str, b: &str, sa: u32, sb: u32) -> GameResult {
        GameResult {
            a: a.into(),
            b: b.into(),
            score_a: sa,
            score_b: sb,
        }
    }

    #[test]
    fn points_then_diff_then_head_to_head() {
        let ps = [p("a", 1), p("b", 2), p("c", 3)];
        // b y c terminan iguales en puntos, diferencia y a favor; c le ganó a b.
        let res = [
            g("a", "b", 2, 0),
            g("a", "c", 0, 2),
            g("b", "c", 1, 2),
            g("b", "a", 3, 0),
        ];
        let t = standings(&ps, &res).unwrap_or_else(|e| unreachable!("{e}"));
        let order: Vec<_> = t
            .iter()
            .map(|r| (r.participant.as_str(), r.points))
            .collect();
        assert_eq!(order, [("c", 6), ("b", 3), ("a", 3)]);
        assert_eq!(t[0].rank, 1);
    }

    #[test]
    fn draws_and_seed_tiebreak() {
        let t = standings(&[p("x", 2), p("y", 1)], &[g("x", "y", 1, 1)])
            .unwrap_or_else(|e| unreachable!("{e}"));
        assert_eq!(t[0].participant, "y"); // empate total: decide la semilla
        assert_eq!(t[0].points, 1);
        assert_eq!(t[1].draws, 1);
    }

    #[test]
    fn rejects_bad_results() {
        let ps = [p("a", 1), p("b", 2)];
        assert_eq!(
            standings(&ps, &[g("a", "z", 1, 0)]),
            Err(Error::UnknownParticipant("z".into()))
        );
        assert_eq!(
            standings(&ps, &[g("a", "a", 1, 0)]),
            Err(Error::SelfMatch("a".into()))
        );
    }
}
