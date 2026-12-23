// Package api expone el contrato OpenAPI de la API de Clutch para que el
// servidor lo publique y las pruebas lo comparen con las rutas reales.
package api

import _ "embed"

// Spec es docs del contrato (openapi.yaml), escrito antes que el código.
//
//go:embed openapi.yaml
var Spec []byte
