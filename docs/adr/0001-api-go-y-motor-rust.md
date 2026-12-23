# 0001. API en Go y motor de brackets en Rust

**Estado:** aceptada

## Contexto

Generar brackets tiene muchas reglas (byes, sembrado, eliminación doble, desempates) y es donde un error se nota en público. El resto del sistema es CRUD con permisos, transacciones y eventos.

## Decisión

- El motor es una librería Rust pura (`services/engine/crates/bracket`) con pruebas de propiedades, expuesta por HTTP (`engine-http`) y compilable a WASM.
- La API en Go es la única que habla con PostgreSQL. Llama al motor por HTTP con tiempo límite y trata sus respuestas como datos externos: los valida antes de guardarlos.
- El contrato entre ambos es OpenAPI (`services/engine/openapi.yaml`).

## Alternativas

- **Todo en Go:** más simple de desplegar, pero el motor pierde las garantías del sistema de tipos de Rust y la posibilidad de correr en el navegador o en el borde con WASM.
- **Todo en Rust:** el ecosistema web de Go es más directo para el CRUD, los permisos y las pruebas de integración que ya se hicieron en Órbita.

## Consecuencias

- Dos servicios que desplegar y una llamada de red al arrancar un torneo (no en cada lectura).
- El motor se puede reutilizar desde la app (WASM) para previsualizar brackets sin servidor.
