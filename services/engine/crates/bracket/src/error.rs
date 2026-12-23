use std::fmt;

/// Errores de entrada. Todos son culpa de quien llama (HTTP 400).
#[derive(Debug, Clone, PartialEq, Eq)]
pub enum Error {
    TooFew { min: usize, got: usize },
    TooMany { max: usize, got: usize },
    InvalidId(String),
    DuplicateId(String),
    InvalidSeed,
    DuplicateSeed(u32),
    UnknownParticipant(String),
    SelfMatch(String),
}

impl fmt::Display for Error {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        match self {
            Error::TooFew { min, got } => {
                write!(f, "se necesitan al menos {min} participantes (hay {got})")
            }
            Error::TooMany { max, got } => {
                write!(f, "el máximo es {max} participantes (hay {got})")
            }
            Error::InvalidId(id) => write!(f, "identificador de participante inválido: {id:?}"),
            Error::DuplicateId(id) => write!(f, "participante repetido: {id}"),
            Error::InvalidSeed => write!(f, "las semillas empiezan en 1"),
            Error::DuplicateSeed(s) => write!(f, "semilla repetida: {s}"),
            Error::UnknownParticipant(id) => {
                write!(f, "resultado con un participante desconocido: {id}")
            }
            Error::SelfMatch(id) => write!(f, "un participante no juega contra sí mismo: {id}"),
        }
    }
}

impl std::error::Error for Error {}
