# Imagen del motor: compilación estática y ejecución sin shell ni root.
FROM rust:1.97-slim AS build
WORKDIR /src
COPY . .
RUN cargo build --release --locked -p engine-http

FROM gcr.io/distroless/cc-debian13:nonroot
COPY --from=build /src/target/release/engine-http /engine
ENV PORT=8081
EXPOSE 8081
USER nonroot
ENTRYPOINT ["/engine"]
