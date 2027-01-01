// Package docs menyediakan berkas OpenAPI yang di-embed ke binary API
// sehingga dokumentasi tetap tersedia tanpa berkas eksternal.
package docs

import _ "embed"

// OpenAPISpec adalah isi docs/openapi.yaml yang dilayani pada /docs/openapi.yaml.
//
//go:embed openapi.yaml
var OpenAPISpec []byte
