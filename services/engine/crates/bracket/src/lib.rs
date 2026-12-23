//! Motor de brackets de Clutch: funciones puras que convierten una lista de
//! participantes sembrados en la estructura completa de un torneo, y una lista
//! de resultados en una tabla de posiciones.
//!
//! Sin estado, sin red y sin base de datos: la API de Go guarda lo que este
//! crate devuelve y sigue los enlaces (`winner_to`, `loser_to`) a medida que se
//! juegan las partidas.

mod double;
mod error;
mod model;
mod propagate;
mod round_robin;
mod seeding;
mod single;
mod standings;

pub use error::Error;
pub use model::{
    Bracket, Format, GameResult, Link, Match, MatchKind, Outcome, Participant, Slot, Source, Stage,
    StandingRow,
};
pub use standings::standings;

/// Límites de participantes por formato.
pub const MAX_ELIMINATION: usize = 256;
pub const MAX_ROUND_ROBIN: usize = 32;
/// Largo máximo del identificador de un participante.
pub const MAX_ID_LEN: usize = 64;

/// Genera el bracket completo de un torneo.
///
/// Los participantes se ordenan por semilla (1 es la mejor). En eliminación,
/// las semillas altas reciben los byes cuando el número no es potencia de dos,
/// y las dos mejores solo pueden cruzarse en la final.
pub fn generate(format: Format, participants: &[Participant]) -> Result<Bracket, Error> {
    let (min, max) = match format {
        Format::SingleElimination => (2, MAX_ELIMINATION),
        Format::DoubleElimination => (3, MAX_ELIMINATION),
        Format::RoundRobin => (2, MAX_ROUND_ROBIN),
    };
    let ids = seeding::ordered_ids(participants, min, max)?;
    let mut matches = match format {
        Format::SingleElimination => single::build(&ids),
        Format::DoubleElimination => double::build(&ids),
        Format::RoundRobin => round_robin::build(&ids),
    };
    propagate::byes(&mut matches);
    Ok(Bracket {
        format,
        participants: ids.len(),
        matches,
    })
}
