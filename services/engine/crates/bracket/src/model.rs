use serde::{Deserialize, Serialize};

#[derive(Debug, Clone, Copy, PartialEq, Eq, Hash, Serialize, Deserialize)]
#[cfg_attr(feature = "openapi", derive(utoipa::ToSchema))]
#[serde(rename_all = "snake_case")]
pub enum Format {
    SingleElimination,
    DoubleElimination,
    RoundRobin,
}

#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
#[cfg_attr(feature = "openapi", derive(utoipa::ToSchema))]
pub struct Participant {
    pub id: String,
    /// 1 es la mejor semilla.
    pub seed: u32,
}

#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
#[cfg_attr(feature = "openapi", derive(utoipa::ToSchema))]
#[serde(rename_all = "snake_case")]
pub enum Stage {
    Winners,
    Losers,
    GrandFinal,
    League,
}

#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
#[cfg_attr(feature = "openapi", derive(utoipa::ToSchema))]
#[serde(rename_all = "snake_case")]
pub enum Outcome {
    Winner,
    Loser,
}

/// De dónde llega el participante de un cupo: el ganador o el perdedor de otra partida.
#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
#[cfg_attr(feature = "openapi", derive(utoipa::ToSchema))]
pub struct Source {
    pub match_id: String,
    pub outcome: Outcome,
}

#[derive(Debug, Clone, PartialEq, Eq, Default, Serialize, Deserialize)]
#[cfg_attr(feature = "openapi", derive(utoipa::ToSchema))]
pub struct Slot {
    /// Conocido desde el inicio (primera ronda o adelantado por un bye).
    pub participant: Option<String>,
    pub source: Option<Source>,
    /// Este cupo nunca se va a llenar (bye).
    pub empty: bool,
}

/// A qué partida y cupo (0 o 1) va un participante.
#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
#[cfg_attr(feature = "openapi", derive(utoipa::ToSchema))]
pub struct Link {
    pub match_id: String,
    pub slot: usize,
}

#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
#[cfg_attr(feature = "openapi", derive(utoipa::ToSchema))]
#[serde(rename_all = "snake_case")]
pub enum MatchKind {
    /// Se juega.
    Normal,
    /// Un cupo nunca se llena: quien llegue al otro avanza sin jugar.
    Bye,
    /// Ningún cupo se llena: la partida no existe en la práctica.
    Void,
}

#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
#[cfg_attr(feature = "openapi", derive(utoipa::ToSchema))]
pub struct Match {
    pub id: String,
    pub stage: Stage,
    pub round: u32,
    pub position: u32,
    pub kind: MatchKind,
    pub slots: [Slot; 2],
    pub winner_to: Option<Link>,
    pub loser_to: Option<Link>,
}

/// Un torneo completo. Las partidas están en orden de juego: los orígenes de
/// cada cupo aparecen antes que la partida que los usa.
#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
#[cfg_attr(feature = "openapi", derive(utoipa::ToSchema))]
pub struct Bracket {
    pub format: Format,
    pub participants: usize,
    pub matches: Vec<Match>,
}

/// Resultado de una partida de liga. Se permiten empates.
#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
#[cfg_attr(feature = "openapi", derive(utoipa::ToSchema))]
pub struct GameResult {
    pub a: String,
    pub b: String,
    pub score_a: u32,
    pub score_b: u32,
}

#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
#[cfg_attr(feature = "openapi", derive(utoipa::ToSchema))]
pub struct StandingRow {
    pub rank: u32,
    pub participant: String,
    pub played: u32,
    pub wins: u32,
    pub draws: u32,
    pub losses: u32,
    pub points: u32,
    pub score_for: u64,
    pub score_against: u64,
    pub score_diff: i64,
}

impl Match {
    pub(crate) fn new(id: String, stage: Stage, round: u32, position: u32) -> Self {
        Match {
            id,
            stage,
            round,
            position,
            kind: MatchKind::Normal,
            slots: [Slot::default(), Slot::default()],
            winner_to: None,
            loser_to: None,
        }
    }
}
