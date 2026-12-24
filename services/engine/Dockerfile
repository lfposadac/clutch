# Imagen del motor: compilación estática y ejecución sin shell ni root.
FROM rust:1.100-slim AS build
WORKDIR /src
# utoipa-swagger-ui descarga Swagger UI con curl al compilar. Solo en esta
# etapa: la imagen final sigue sin shell ni herramientas.
RUN apt-get update && apt-get install -y --no-install-recommends curl ca-certificates \
    && rm -rf /var/lib/apt/lists/*
COPY . .
RUN cargo build --release --locked -p engine-http

FROM gcr.io/distroless/cc-debian13:nonroot
COPY --from=build /src/target/release/engine-http /engine
ENV PORT=8081
EXPOSE 8081
USER nonroot
ENTRYPOINT ["/engine"]
