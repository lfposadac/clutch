use std::collections::HashMap;

use crate::model::{Match, MatchKind, Outcome};

/// Marca los byes y adelanta a quien ya se sabe que avanza.
///
/// Un cupo queda vacío para siempre si no tiene participante ni origen, si su
/// origen es una partida inexistente (`Void`), o si espera al perdedor de un
/// bye (en un bye nadie pierde). Una partida con un cupo vacío es un bye; con
/// los dos, no existe. Si el que avanza de un bye ya se conoce, se coloca de
/// una vez en la partida siguiente.
///
/// Recorre las partidas en orden: los orígenes siempre aparecen antes.
pub(crate) fn byes(matches: &mut [Match]) {
    let mut kind: HashMap<String, MatchKind> = HashMap::new();
    let mut advancing: HashMap<String, String> = HashMap::new();

    for m in matches.iter_mut() {
        for slot in &mut m.slots {
            slot.empty = match &slot.source {
                None => slot.participant.is_none(),
                Some(src) => match (kind.get(&src.match_id), src.outcome) {
                    (Some(MatchKind::Void), _) | (Some(MatchKind::Bye), Outcome::Loser) => true,
                    (Some(MatchKind::Bye), Outcome::Winner) => {
                        if let Some(p) = advancing.get(&src.match_id) {
                            slot.participant = Some(p.clone());
                        }
                        false
                    }
                    _ => false,
                },
            };
        }
        m.kind = match (m.slots[0].empty, m.slots[1].empty) {
            (true, true) => MatchKind::Void,
            (true, false) | (false, true) => MatchKind::Bye,
            (false, false) => MatchKind::Normal,
        };
        if m.kind == MatchKind::Bye {
            let live = if m.slots[0].empty {
                &m.slots[1]
            } else {
                &m.slots[0]
            };
            if let Some(p) = &live.participant {
                advancing.insert(m.id.clone(), p.clone());
            }
        }
        kind.insert(m.id.clone(), m.kind);
    }
}
