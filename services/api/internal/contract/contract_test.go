// Package contract verifica que openapi.yaml y el router digan lo mismo.
package contract

import (
	"io"
	"log/slog"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.yaml.in/yaml/v3"

	api "github.com/lfposadac/clutch/services/api"
	"github.com/lfposadac/clutch/services/api/internal/adapters/httpapi"
)

// Rutas internas que no son parte del contrato (archivos de Swagger UI).
var internal = []string{"GET /docs/{file}"}

func TestOpenAPIMatchesRoutes(t *testing.T) {
	var doc struct {
		OpenAPI string                    `yaml:"openapi"`
		Paths   map[string]map[string]any `yaml:"paths"`
	}
	require.NoError(t, yaml.Unmarshal(api.Spec, &doc))
	require.Equal(t, "3.1.0", doc.OpenAPI)

	var documented []string
	for path, ops := range doc.Paths {
		for method := range ops {
			if method != "parameters" {
				documented = append(documented, strings.ToUpper(method)+" "+path)
			}
		}
	}
	var served []string
	for _, r := range httpapi.Routes(httpapi.Deps{Log: slog.New(slog.NewTextHandler(io.Discard, nil))}) {
		if key := r.Method + " " + r.Path; !slices.Contains(internal, key) {
			served = append(served, key)
		}
	}
	slices.Sort(documented)
	slices.Sort(served)
	assert.Equal(t, documented, served, "openapi.yaml y el router no coinciden")
}
