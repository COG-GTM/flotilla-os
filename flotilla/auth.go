package flotilla

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"net/http"
	"strings"
)

const (
	apiKeyHeader    = "X-Api-Key"
	healthCheckPath = "/api/v6/health"
)

// requireAPIKey rejects with 401 every request, except the health check, that
// does not present one of apiKeys in the X-Api-Key header or as an
// `Authorization: Bearer` token. With no keys configured every request is rejected.
func requireAPIKey(apiKeys []string, next http.Handler) http.Handler {
	keyHashes := make([][32]byte, 0, len(apiKeys))
	for _, k := range apiKeys {
		keyHashes = append(keyHashes, sha256.Sum256([]byte(k)))
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet && r.URL.Path == healthCheckPath {
			next.ServeHTTP(w, r)
			return
		}

		presented := r.Header.Get(apiKeyHeader)
		if auth := r.Header.Get("Authorization"); presented == "" && len(auth) > len("Bearer ") && strings.EqualFold(auth[:len("Bearer ")], "Bearer ") {
			presented = strings.TrimSpace(auth[len("Bearer "):])
		}

		authorized := false
		if presented != "" {
			presentedHash := sha256.Sum256([]byte(presented))
			for _, h := range keyHashes {
				if subtle.ConstantTimeCompare(presentedHash[:], h[:]) == 1 {
					authorized = true
				}
			}
		}

		if !authorized {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.Header().Set("WWW-Authenticate", `Bearer realm="flotilla"`)
			w.WriteHeader(http.StatusUnauthorized)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"error": "missing or invalid API key"})
			return
		}
		next.ServeHTTP(w, r)
	})
}
