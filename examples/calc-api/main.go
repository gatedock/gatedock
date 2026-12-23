// Command calc-api is an api-only Calculator Docked App.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"strconv"
)

func main() {
	addr := flag.String("listen", ":8093", "listen address")
	key := flag.String("discovery-key", "dev-secret", "App Discovery shared secret")
	flag.Parse()

	app := &API{Key: *key}
	mux := http.NewServeMux()
	mux.HandleFunc("/.well-known/gatedock", app.requireKey(app.discovery))
	mux.HandleFunc("/.well-known/gatedock/permissions", app.requireKey(app.permissions))
	mux.HandleFunc("/openapi.json", app.openapi)
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	mux.HandleFunc("/api/add", app.add)

	log.Printf("API Calculator listening on %s", *addr)
	log.Fatal(http.ListenAndServe(*addr, mux))
}

// API is the headless calculator Docked App.
type API struct {
	Key string
}

func (a *API) requireKey(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if a.Key != "" && r.Header.Get("X-GateDock-Discovery-Key") != a.Key {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		next(w, r)
	}
}

func (a *API) discovery(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]any{
		"discoveryVersion": "0.1",
		"name":             "API Calculator",
		"version":          "0.1.0",
		"uiMode":           "api-only",
		"routes": []map[string]any{
			{"path": "/api/add", "methods": []string{"GET", "POST"}, "requires": "/Calc/*", "scripts": true},
			{"path": "/healthz", "methods": []string{"GET"}, "requires": "/Calc/*"},
			{"path": "/openapi.json", "methods": []string{"GET"}, "requires": "/Calc/*"},
		},
		"health":              map[string]string{"path": "/healthz"},
		"permissionsEndpoint": "/.well-known/gatedock/permissions",
		"openapi_url":         "/openapi.json",
		"presetRoles": []map[string]any{
			{"name": "Calc_API_User", "label": "Calculator API User", "permissions": []string{"/Calc/*"}},
		},
		"dependencies": []any{},
	})
}

func (a *API) permissions(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]any{
		"categories": []map[string]any{
			{
				"category": "Routes", "path": "/Calc", "label": "Calculator Routes",
				"children": []map[string]string{
					{"path": "/Calc/*", "label": "All calculator routes"},
				},
			},
		},
	})
}

func (a *API) openapi(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]any{
		"openapi": "3.0.3",
		"info": map[string]any{
			"title":   "API Calculator",
			"version": "0.1.0",
			"description": "Headless calculator Docked App. Call through GateDock at /apps/<instance>/api/add " +
				"with a session cookie or Bearer PAT.",
		},
		"servers": []map[string]any{
			{"url": "/", "description": "Docked App origin (GateDock rewrites to /apps/<id>)"},
		},
		"paths": map[string]any{
			"/api/add": map[string]any{
				"get": map[string]any{
					"operationId": "addGet",
					"summary":     "Add two numbers (query)",
					"parameters": []map[string]any{
						{"name": "a", "in": "query", "required": true, "schema": map[string]any{"type": "number"}},
						{"name": "b", "in": "query", "required": true, "schema": map[string]any{"type": "number"}},
					},
					"responses": map[string]any{
						"200": map[string]any{
							"description": "Sum",
							"content": map[string]any{
								"application/json": map[string]any{
									"schema": map[string]any{
										"type": "object",
										"properties": map[string]any{
											"a": map[string]any{"type": "number"}, "b": map[string]any{"type": "number"}, "sum": map[string]any{"type": "number"},
											"user": map[string]any{"type": "string"}, "auth_type": map[string]any{"type": "string"},
										},
									},
								},
							},
						},
					},
				},
				"post": map[string]any{
					"operationId": "addPost",
					"summary":     "Add two numbers (JSON body)",
					"requestBody": map[string]any{
						"required": true,
						"content": map[string]any{
							"application/json": map[string]any{
								"schema": map[string]any{
									"type":     "object",
									"required": []string{"a", "b"},
									"properties": map[string]any{
										"a": map[string]any{"type": "number"},
										"b": map[string]any{"type": "number"},
									},
								},
							},
						},
					},
					"responses": map[string]any{
						"200": map[string]any{
							"description": "Sum",
							"content": map[string]any{
								"application/json": map[string]any{
									"schema": map[string]any{
										"type": "object",
										"properties": map[string]any{
											"a": map[string]any{"type": "number"}, "b": map[string]any{"type": "number"}, "sum": map[string]any{"type": "number"},
										},
									},
								},
							},
						},
					},
				},
			},
		},
	})
}

func (a *API) add(w http.ResponseWriter, r *http.Request) {
	var av, bv float64
	var err error
	switch r.Method {
	case http.MethodGet:
		av, err = strconv.ParseFloat(r.URL.Query().Get("a"), 64)
		if err != nil {
			writeErr(w, http.StatusBadRequest, "a must be a number")
			return
		}
		bv, err = strconv.ParseFloat(r.URL.Query().Get("b"), 64)
		if err != nil {
			writeErr(w, http.StatusBadRequest, "b must be a number")
			return
		}
	case http.MethodPost:
		var body struct {
			A *float64 `json:"a"`
			B *float64 `json:"b"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.A == nil || body.B == nil {
			writeErr(w, http.StatusBadRequest, "a and b must be numbers")
			return
		}
		av, bv = *body.A, *body.B
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	sum := av + bv
	user := r.Header.Get("X-GateDock-User")
	authType := "header"
	if r.Header.Get("X-GateDock-Assertion") != "" {
		authType = "assertion"
	}
	w.Header().Set("X-GateDock-Audit-Note", fmt.Sprintf("added %g + %g = %g", av, bv, sum))
	writeJSON(w, map[string]any{
		"a": av, "b": bv, "sum": sum,
		"user": user, "auth_type": authType,
	})
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
