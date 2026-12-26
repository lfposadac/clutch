//! El motor de brackets en el navegador. La demo web de Clutch genera los
//! cruces y las tablas con este mismo código, sin el servicio HTTP: entra JSON
//! con la forma de `POST /v1/brackets` y `POST /v1/standings`, y sale JSON.

use serde::Deserialize;
use wasm_bindgen::prelude::wasm_bindgen;

use bracket::{Format, GameResult, Participant};

#[derive(Deserialize)]
struct BracketRequest {
    format: Format,
    participants: Vec<Participant>,
}

#[derive(Deserialize)]
struct StandingsRequest {
    participants: Vec<Participant>,
    results: Vec<GameResult>,
}

fn error(message: String) -> String {
    serde_json::json!({ "error": message }).to_string()
}

/// `{format, participants}` → el bracket completo, o `{error}`.
pub fn generate_json(input: &str) -> String {
    match serde_json::from_str::<BracketRequest>(input) {
        Ok(req) => match bracket::generate(req.format, &req.participants) {
            Ok(b) => serde_json::to_string(&b).unwrap_or_else(|e| error(e.to_string())),
            Err(e) => error(e.to_string()),
        },
        Err(e) => error(e.to_string()),
    }
}

/// `{participants, results}` → filas de la tabla, o `{error}`.
pub fn standings_json(input: &str) -> String {
    match serde_json::from_str::<StandingsRequest>(input) {
        Ok(req) => match bracket::standings(&req.participants, &req.results) {
            Ok(rows) => serde_json::to_string(&rows).unwrap_or_else(|e| error(e.to_string())),
            Err(e) => error(e.to_string()),
        },
        Err(e) => error(e.to_string()),
    }
}

#[wasm_bindgen]
pub fn generate(input: &str) -> String {
    generate_json(input)
}

#[wasm_bindgen]
pub fn standings(input: &str) -> String {
    standings_json(input)
}

#[cfg(test)]
mod tests {
    use super::*;

    fn players(n: u32) -> String {
        (1..=n)
            .map(|i| format!(r#"{{"id":"p{i}","seed":{i}}}"#))
            .collect::<Vec<_>>()
            .join(",")
    }

    #[test]
    fn generates_the_same_bracket_as_the_library() {
        let input = format!(
            r#"{{"format":"single_elimination","participants":[{}]}}"#,
            players(6)
        );
        let out: serde_json::Value =
            serde_json::from_str(&generate_json(&input)).unwrap_or_default();
        let matches = out["matches"].as_array().cloned().unwrap_or_default();
        assert_eq!(out["participants"], 6);
        // 8 cupos: 4 + 2 + 1 partidas; las semillas 1 y 2 tienen bye.
        assert_eq!(matches.len(), 7);
        assert_eq!(matches.iter().filter(|m| m["kind"] == "bye").count(), 2);
    }

    #[test]
    fn errors_come_back_as_json() {
        let out = generate_json(
            r#"{"format":"single_elimination","participants":[{"id":"a","seed":1}]}"#,
        );
        assert!(out.contains("\"error\""));
        assert!(generate_json("no es json").contains("\"error\""));
        assert!(standings_json("{}").contains("\"error\""));
    }

    #[test]
    fn standings_rank_by_points() {
        let input = format!(
            r#"{{"participants":[{}],"results":[{{"a":"p1","b":"p2","score_a":0,"score_b":2}}]}}"#,
            players(2)
        );
        let rows: serde_json::Value =
            serde_json::from_str(&standings_json(&input)).unwrap_or_default();
        assert_eq!(rows[0]["participant"], "p2");
        assert_eq!(rows[0]["points"], 3);
    }
}
