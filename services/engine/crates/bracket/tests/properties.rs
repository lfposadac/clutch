//! Propiedades del motor con torneos simulados: para cualquier número de
//! participantes y cualquier secuencia de resultados, el bracket es coherente y
//! termina con un campeón.

use std::collections::{HashMap, HashSet};

use bracket::{Bracket, Format, GameResult, MatchKind, Participant, Stage, generate, standings};
use proptest::prelude::*;

fn players(n: usize) -> Vec<Participant> {
    (1..=n)
        .map(|s| Participant {
            id: format!("p{s}"),
            seed: s as u32,
        })
        .collect()
}

/// Recorre el bracket en orden, eligiendo ganadores con `pick`. Devuelve el
/// campeón y las derrotas de cada participante. Falla si algún cupo no está
/// lleno cuando su partida debe jugarse.
fn simulate(
    b: &Bracket,
    mut pick: impl FnMut() -> bool,
) -> Result<(String, HashMap<String, u32>), String> {
    let mut seats: HashMap<String, [Option<String>; 2]> = b
        .matches
        .iter()
        .map(|m| {
            (
                m.id.clone(),
                [
                    m.slots[0].participant.clone(),
                    m.slots[1].participant.clone(),
                ],
            )
        })
        .collect();
    let mut losses: HashMap<String, u32> = HashMap::new();
    let mut last_winner = None;
    for m in &b.matches {
        let s = seats[&m.id].clone();
        let (winner, loser) = match m.kind {
            MatchKind::Void => continue,
            MatchKind::Bye => {
                let live = if m.slots[0].empty { &s[1] } else { &s[0] };
                (
                    live.clone()
                        .ok_or(format!("{}: bye sin participante", m.id))?,
                    None,
                )
            }
            MatchKind::Normal => {
                let a = s[0].clone().ok_or(format!("{}: cupo 0 vacío", m.id))?;
                let c = s[1].clone().ok_or(format!("{}: cupo 1 vacío", m.id))?;
                if a == c {
                    return Err(format!("{}: {a} contra sí mismo", m.id));
                }
                if pick() { (a, Some(c)) } else { (c, Some(a)) }
            }
        };
        let mut place = |link: &Option<bracket::Link>, who: &String| -> Result<(), String> {
            if let Some(l) = link {
                let seat = &mut seats.get_mut(&l.match_id).ok_or("destino inexistente")?[l.slot];
                match seat {
                    Some(prev) if prev != who => {
                        return Err(format!(
                            "{}: cupo {} ocupado por {prev}",
                            l.match_id, l.slot
                        ));
                    }
                    _ => *seat = Some(who.clone()),
                }
            }
            Ok(())
        };
        place(&m.winner_to, &winner)?;
        if let Some(l) = &loser {
            *losses.entry(l.clone()).or_default() += 1;
            place(&m.loser_to, l)?;
        }
        if m.winner_to.is_none() {
            last_winner = Some(winner);
        }
    }
    Ok((last_winner.ok_or("sin campeón")?, losses))
}

/// Estructura: IDs únicos, orígenes antes que su partida, cada cupo alimentado
/// por un solo origen y enlaces coherentes con los orígenes.
fn check_structure(b: &Bracket) -> Result<(), String> {
    let mut seen = HashSet::new();
    let mut fed = HashSet::new();
    let by_id: HashMap<&str, &bracket::Match> =
        b.matches.iter().map(|m| (m.id.as_str(), m)).collect();
    for m in &b.matches {
        if !seen.insert(m.id.as_str()) {
            return Err(format!("ID repetido {}", m.id));
        }
        for (i, s) in m.slots.iter().enumerate() {
            if let Some(src) = &s.source {
                if !seen.contains(src.match_id.as_str()) {
                    return Err(format!("{} usa {} antes de que exista", m.id, src.match_id));
                }
                let from = by_id[src.match_id.as_str()];
                let link = match src.outcome {
                    bracket::Outcome::Winner => &from.winner_to,
                    bracket::Outcome::Loser => &from.loser_to,
                };
                match link {
                    Some(l) if l.match_id == m.id && l.slot == i => {}
                    _ => return Err(format!("{} -> {}: enlace incoherente", src.match_id, m.id)),
                }
            }
        }
        for l in [&m.winner_to, &m.loser_to].into_iter().flatten() {
            if !fed.insert((l.match_id.clone(), l.slot)) {
                return Err(format!("dos orígenes para {} cupo {}", l.match_id, l.slot));
            }
        }
    }
    Ok(())
}

proptest! {
    #![proptest_config(ProptestConfig::with_cases(200))]

    #[test]
    fn single_elimination(n in 2usize..=256, choices in proptest::collection::vec(any::<bool>(), 512)) {
        let b = generate(Format::SingleElimination, &players(n)).map_err(|e| TestCaseError::fail(e.to_string()))?;
        check_structure(&b).map_err(TestCaseError::fail)?;
        let played = b.matches.iter().filter(|m| m.kind == MatchKind::Normal).count();
        prop_assert_eq!(played, n - 1);
        let mut c = choices.into_iter().cycle();
        let (champion, losses) = simulate(&b, || c.next().unwrap_or(true)).map_err(TestCaseError::fail)?;
        prop_assert!(!losses.contains_key(&champion));
        prop_assert_eq!(losses.len(), n - 1);
        prop_assert!(losses.values().all(|&l| l == 1));
    }

    #[test]
    fn top_seeds_meet_only_in_the_final(n in 2usize..=256) {
        let b = generate(Format::SingleElimination, &players(n)).map_err(|e| TestCaseError::fail(e.to_string()))?;
        // Si siempre gana la mejor semilla, la final es 1 contra 2.
        let seed = |id: &String| id[1..].parse::<u32>().unwrap_or(u32::MAX);
        let mut seats: HashMap<String, Vec<String>> = HashMap::new();
        let mut finalists = vec![];
        for m in &b.matches {
            let mut here: Vec<String> = m.slots.iter().filter_map(|s| s.participant.clone()).collect();
            here.extend(seats.remove(&m.id).unwrap_or_default());
            here.sort_by_key(seed);
            here.dedup();
            match &m.winner_to {
                Some(l) => if let Some(w) = here.first() { seats.entry(l.match_id.clone()).or_default().push(w.clone()); },
                None => finalists = here,
            }
        }
        prop_assert_eq!(finalists, vec!["p1".to_string(), "p2".to_string()]);
    }

    #[test]
    fn double_elimination(n in 3usize..=256, choices in proptest::collection::vec(any::<bool>(), 1024)) {
        let b = generate(Format::DoubleElimination, &players(n)).map_err(|e| TestCaseError::fail(e.to_string()))?;
        check_structure(&b).map_err(TestCaseError::fail)?;
        prop_assert_eq!(b.matches.last().map(|m| m.stage), Some(Stage::GrandFinal));
        let mut c = choices.into_iter().cycle();
        let (champion, losses) = simulate(&b, || c.next().unwrap_or(true)).map_err(TestCaseError::fail)?;
        prop_assert!(losses.get(&champion).copied().unwrap_or(0) <= 1);
        // Todos menos el campeón quedan eliminados; solo quien pierde la gran
        // final puede quedar con una sola derrota.
        prop_assert_eq!(losses.len() + usize::from(!losses.contains_key(&champion)), n);
        let one_loss = losses.iter().filter(|&(p, &l)| *p != champion && l == 1).count();
        prop_assert!(one_loss <= 1);
        prop_assert!(losses.iter().all(|(p, l)| *p == champion || (1..=2).contains(l)));
    }

    #[test]
    fn round_robin(n in 2usize..=32) {
        let b = generate(Format::RoundRobin, &players(n)).map_err(|e| TestCaseError::fail(e.to_string()))?;
        prop_assert_eq!(b.matches.len(), n * (n - 1) / 2);
        let mut pairs = HashSet::new();
        let mut per_round: HashMap<u32, HashSet<String>> = HashMap::new();
        for m in &b.matches {
            let (a, c) = (m.slots[0].participant.clone().unwrap_or_default(), m.slots[1].participant.clone().unwrap_or_default());
            let key = if a < c { (a.clone(), c.clone()) } else { (c.clone(), a.clone()) };
            prop_assert!(pairs.insert(key), "pareja repetida");
            let r = per_round.entry(m.round).or_default();
            prop_assert!(r.insert(a) && r.insert(c), "alguien juega dos veces en la ronda {}", m.round);
        }
    }

    #[test]
    fn standings_are_a_permutation(n in 2usize..=12, scores in proptest::collection::vec((0u32..5, 0u32..5), 66)) {
        let ps = players(n);
        let b = generate(Format::RoundRobin, &ps).map_err(|e| TestCaseError::fail(e.to_string()))?;
        let results: Vec<GameResult> = b.matches.iter().zip(scores.iter().cycle()).map(|(m, &(sa, sb))| GameResult {
            a: m.slots[0].participant.clone().unwrap_or_default(),
            b: m.slots[1].participant.clone().unwrap_or_default(),
            score_a: sa, score_b: sb,
        }).collect();
        let table = standings(&ps, &results).map_err(|e| TestCaseError::fail(e.to_string()))?;
        prop_assert_eq!(table.len(), n);
        prop_assert!(table.windows(2).all(|w| w[0].points >= w[1].points));
        let total_played: u32 = table.iter().map(|r| r.played).sum();
        prop_assert_eq!(total_played as usize, 2 * results.len());
        prop_assert_eq!(table.iter().map(|r| r.score_diff).sum::<i64>(), 0);
    }
}

#[test]
fn serializes_as_snake_case_json() {
    let b =
        generate(Format::DoubleElimination, &players(4)).unwrap_or_else(|e| unreachable!("{e}"));
    let json = serde_json::to_string(&b).unwrap_or_default();
    assert!(json.contains(r#""format":"double_elimination""#));
    assert!(json.contains(r#""stage":"grand_final""#));
    assert!(json.contains(r#""kind":"normal""#));
}
