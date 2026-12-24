use std::time::Duration;

use axum::extract::rejection::JsonRejection;
use axum::extract::{Request, State};
use axum::http::{HeaderValue, StatusCode, header};
use axum::middleware::{self, Next};
use axum::response::{IntoResponse, Response};
use axum::routing::{get, post};
use axum::{Json, Router};
use bracket::{Bracket, Format, GameResult, Participant, StandingRow};
use serde::{Deserialize, Serialize};
use subtle::ConstantTimeEq;
use tower::ServiceBuilder;
use tower::limit::ConcurrencyLimitLayer;
use tower_http::limit::RequestBodyLimitLayer;
use tower_http::request_id::{MakeRequestUuid, PropagateRequestIdLayer, SetRequestIdLayer};
use tower_http::set_header::SetResponseHeaderLayer;
use tower_http::timeout::TimeoutLayer;
use tower_http::trace::TraceLayer;
use utoipa::OpenApi;
use utoipa_swagger_ui::SwaggerUi;

/// 256 participantes con IDs de 64 caracteres caben de sobra en 64 KiB.
const MAX_BODY: usize = 64 * 1024;
const TIMEOUT: Duration = Duration::from_secs(5);
const MAX_IN_FLIGHT: usize = 64;

#[derive(Clone, Default)]
pub struct Config {
    /// Si está definido, `/v1/*` exige `Authorization: Bearer <token>`.
    pub token: Option<String>,
}

impl Config {
    pub fn from_env() -> Result<Self, String> {
        let token = std::env::var("ENGINE_TOKEN").ok().filter(|t| !t.is_empty());
        if let Some(t) = &token
            && t.len() < 32
        {
            return Err("ENGINE_TOKEN debe tener al menos 32 caracteres".into());
        }
        Ok(Config { token })
    }
}

#[derive(OpenApi)]
#[openapi(
    info(
        title = "Clutch · motor de brackets",
        version = "0.1.0",
        description = "Funciones puras: genera brackets (eliminación simple y doble, liga) y calcula tablas. Sin estado ni base de datos."
    ),
    paths(health, create_bracket, compute_standings),
    components(schemas(BracketRequest, StandingsRequest, ErrorBody, Bracket, StandingRow)),
    modifiers(&BearerAuth),
    tags((name = "motor", description = "Brackets y tablas"))
)]
pub struct ApiDoc;

struct BearerAuth;

impl utoipa::Modify for BearerAuth {
    fn modify(&self, openapi: &mut utoipa::openapi::OpenApi) {
        use utoipa::openapi::security::{HttpAuthScheme, HttpBuilder, SecurityScheme};
        if let Some(c) = openapi.components.as_mut() {
            c.add_security_scheme(
                "token",
                SecurityScheme::Http(HttpBuilder::new().scheme(HttpAuthScheme::Bearer).build()),
            );
        }
    }
}

#[derive(Debug, Deserialize, utoipa::ToSchema)]
pub struct BracketRequest {
    pub format: Format,
    pub participants: Vec<Participant>,
}

#[derive(Debug, Deserialize, utoipa::ToSchema)]
pub struct StandingsRequest {
    pub participants: Vec<Participant>,
    pub results: Vec<GameResult>,
}

#[derive(Debug, Serialize, utoipa::ToSchema)]
pub struct ErrorBody {
    pub error: String,
}

pub struct ApiError(StatusCode, String);

impl IntoResponse for ApiError {
    fn into_response(self) -> Response {
        (self.0, Json(ErrorBody { error: self.1 })).into_response()
    }
}

impl From<bracket::Error> for ApiError {
    fn from(e: bracket::Error) -> Self {
        ApiError(StatusCode::BAD_REQUEST, e.to_string())
    }
}

impl From<JsonRejection> for ApiError {
    fn from(r: JsonRejection) -> Self {
        // El detalle de serde dice qué campo falló, sin exponer nada interno.
        ApiError(r.status(), r.body_text())
    }
}

pub fn router(config: Config) -> Router {
    let v1 = Router::new()
        .route("/v1/brackets", post(create_bracket))
        .route("/v1/standings", post(compute_standings))
        .route_layer(middleware::from_fn_with_state(
            config.clone(),
            require_token,
        ))
        .layer(SetResponseHeaderLayer::overriding(
            header::CACHE_CONTROL,
            HeaderValue::from_static("no-store"),
        ))
        .layer(SetResponseHeaderLayer::overriding(
            header::CONTENT_SECURITY_POLICY,
            HeaderValue::from_static("default-src 'none'; frame-ancestors 'none'"),
        ));

    Router::new()
        .route("/healthz", get(health))
        .merge(v1)
        .merge(SwaggerUi::new("/docs").url("/openapi.json", ApiDoc::openapi()))
        .fallback(|| async { ApiError(StatusCode::NOT_FOUND, "ruta inexistente".into()) })
        .layer(
            ServiceBuilder::new()
                .layer(SetRequestIdLayer::x_request_id(MakeRequestUuid))
                .layer(PropagateRequestIdLayer::x_request_id())
                .layer(TraceLayer::new_for_http())
                .layer(TimeoutLayer::with_status_code(
                    StatusCode::SERVICE_UNAVAILABLE,
                    TIMEOUT,
                ))
                .layer(ConcurrencyLimitLayer::new(MAX_IN_FLIGHT))
                .layer(RequestBodyLimitLayer::new(MAX_BODY))
                .layer(SetResponseHeaderLayer::overriding(
                    header::X_CONTENT_TYPE_OPTIONS,
                    HeaderValue::from_static("nosniff"),
                ))
                .layer(SetResponseHeaderLayer::overriding(
                    header::REFERRER_POLICY,
                    HeaderValue::from_static("no-referrer"),
                )),
        )
        .with_state(config)
}

/// Exige el token compartido con la API, comparado en tiempo constante.
async fn require_token(
    State(config): State<Config>,
    req: Request,
    next: Next,
) -> Result<Response, ApiError> {
    if let Some(expected) = &config.token {
        let given = req
            .headers()
            .get(header::AUTHORIZATION)
            .and_then(|v| v.to_str().ok())
            .and_then(|v| v.strip_prefix("Bearer "))
            .unwrap_or_default();
        if !bool::from(given.as_bytes().ct_eq(expected.as_bytes())) {
            return Err(ApiError(StatusCode::UNAUTHORIZED, "token inválido".into()));
        }
    }
    Ok(next.run(req).await)
}

#[utoipa::path(get, path = "/healthz", tag = "motor", responses((status = 200, description = "Vivo")))]
async fn health() -> &'static str {
    "ok"
}

/// Genera el bracket completo de un torneo.
#[utoipa::path(
    post,
    path = "/v1/brackets",
    tag = "motor",
    request_body = BracketRequest,
    security(("token" = [])),
    responses(
        (status = 200, body = Bracket, description = "Partidas en orden de juego"),
        (status = 400, body = ErrorBody, description = "Participantes inválidos"),
        (status = 401, body = ErrorBody, description = "Falta el token del motor o no coincide"),
        (status = 413, description = "Cuerpo de más de 64 KiB"),
    )
)]
async fn create_bracket(
    body: Result<Json<BracketRequest>, JsonRejection>,
) -> Result<Json<Bracket>, ApiError> {
    let Json(req) = body?;
    Ok(Json(bracket::generate(req.format, &req.participants)?))
}

/// Tabla de posiciones de una liga.
#[utoipa::path(
    post,
    path = "/v1/standings",
    tag = "motor",
    request_body = StandingsRequest,
    security(("token" = [])),
    responses(
        (status = 200, body = Vec<StandingRow>, description = "Tabla ordenada por puntos y desempates"),
        (status = 400, body = ErrorBody, description = "Resultados con participantes desconocidos o marcadores inválidos"),
        (status = 401, body = ErrorBody, description = "Falta el token del motor o no coincide"),
    )
)]
async fn compute_standings(
    body: Result<Json<StandingsRequest>, JsonRejection>,
) -> Result<Json<Vec<StandingRow>>, ApiError> {
    let Json(req) = body?;
    Ok(Json(bracket::standings(&req.participants, &req.results)?))
}

#[cfg(test)]
mod tests {
    use axum::body::Body;
    use axum::http::Request;
    use http_body_util::BodyExt;
    use tower::ServiceExt;

    use super::*;

    async fn call(
        app: Router,
        method: &str,
        path: &str,
        body: &str,
        token: Option<&str>,
    ) -> (StatusCode, String) {
        let mut req = Request::builder()
            .method(method)
            .uri(path)
            .header("content-type", "application/json");
        if let Some(t) = token {
            req = req.header("authorization", format!("Bearer {t}"));
        }
        let res = app
            .oneshot(req.body(Body::from(body.to_owned())).unwrap_or_default())
            .await
            .unwrap_or_else(|e| match e {});
        let status = res.status();
        let bytes = res
            .into_body()
            .collect()
            .await
            .map(|b| b.to_bytes())
            .unwrap_or_default();
        (status, String::from_utf8_lossy(&bytes).into_owned())
    }

    const FOUR: &str = r#"{"format":"single_elimination","participants":[
        {"id":"a","seed":1},{"id":"b","seed":2},{"id":"c","seed":3},{"id":"d","seed":4}]}"#;

    #[tokio::test]
    async fn generates_a_bracket() {
        let (status, body) = call(
            router(Config::default()),
            "POST",
            "/v1/brackets",
            FOUR,
            None,
        )
        .await;
        assert_eq!(status, StatusCode::OK, "{body}");
        let v: serde_json::Value = serde_json::from_str(&body).unwrap_or_default();
        assert_eq!(v["matches"].as_array().map(Vec::len), Some(3));
        assert_eq!(v["format"], "single_elimination");
    }

    #[tokio::test]
    async fn bad_input_is_400_with_a_message() {
        let dup =
            r#"{"format":"round_robin","participants":[{"id":"a","seed":1},{"id":"a","seed":2}]}"#;
        let (status, body) =
            call(router(Config::default()), "POST", "/v1/brackets", dup, None).await;
        assert_eq!(status, StatusCode::BAD_REQUEST);
        assert!(body.contains("repetido"), "{body}");

        let (status, _) = call(
            router(Config::default()),
            "POST",
            "/v1/brackets",
            r#"{"format":"swiss","participants":[]}"#,
            None,
        )
        .await;
        assert!(status.is_client_error());
    }

    #[tokio::test]
    async fn rejects_large_bodies() {
        let big = format!(
            r#"{{"format":"round_robin","participants":[],"pad":"{}"}}"#,
            "x".repeat(MAX_BODY)
        );
        let (status, _) = call(
            router(Config::default()),
            "POST",
            "/v1/brackets",
            &big,
            None,
        )
        .await;
        assert_eq!(status, StatusCode::PAYLOAD_TOO_LARGE);
    }

    #[tokio::test]
    async fn token_is_required_when_configured() {
        let token = "t".repeat(40);
        let app = || {
            router(Config {
                token: Some(token.clone()),
            })
        };
        assert_eq!(
            call(app(), "POST", "/v1/brackets", FOUR, None).await.0,
            StatusCode::UNAUTHORIZED
        );
        assert_eq!(
            call(app(), "POST", "/v1/brackets", FOUR, Some("otro"))
                .await
                .0,
            StatusCode::UNAUTHORIZED
        );
        assert_eq!(
            call(app(), "POST", "/v1/brackets", FOUR, Some(&token))
                .await
                .0,
            StatusCode::OK
        );
        // La salud y la documentación no piden token.
        assert_eq!(
            call(app(), "GET", "/healthz", "", None).await.0,
            StatusCode::OK
        );
        assert_eq!(
            call(app(), "GET", "/openapi.json", "", None).await.0,
            StatusCode::OK
        );
    }

    #[tokio::test]
    async fn standings_endpoint() {
        let body = r#"{"participants":[{"id":"a","seed":1},{"id":"b","seed":2}],
            "results":[{"a":"a","b":"b","score_a":0,"score_b":2}]}"#;
        let (status, out) = call(
            router(Config::default()),
            "POST",
            "/v1/standings",
            body,
            None,
        )
        .await;
        assert_eq!(status, StatusCode::OK, "{out}");
        assert!(out.starts_with(r#"[{"rank":1,"participant":"b""#), "{out}");
    }

    #[tokio::test]
    async fn unknown_routes_are_json_404() {
        let (status, body) = call(router(Config::default()), "GET", "/nada", "", None).await;
        assert_eq!(status, StatusCode::NOT_FOUND);
        assert!(body.contains("error"));
    }

    /// El contrato publicado (`openapi.json`) es el que genera el código.
    /// Para actualizarlo: `UPDATE_OPENAPI=1 cargo test -p engine-http`.
    #[test]
    fn published_contract_matches_the_code() {
        let path = concat!(env!("CARGO_MANIFEST_DIR"), "/../../openapi.json");
        let generated = ApiDoc::openapi().to_pretty_json().unwrap_or_default() + "\n";
        if std::env::var("UPDATE_OPENAPI").is_ok() {
            let _ = std::fs::write(path, &generated);
        }
        let published = std::fs::read_to_string(path).unwrap_or_default();
        assert!(
            published == generated,
            "openapi.json desactualizado: UPDATE_OPENAPI=1 cargo test -p engine-http"
        );
    }
}
