package handler

import (
 "encoding/json"
 "net/http"
 "strings"
)
type response map[string]any
func Handler(w http.ResponseWriter,r *http.Request){w.Header().Set("Content-Type","application/json");w.Header().Set("Access-Control-Allow-Origin","*");if r.Method==http.MethodOptions{w.WriteHeader(http.StatusNoContent);return};switch{case strings.HasSuffix(r.URL.Path,"/health"):json.NewEncoder(w).Encode(response{"ok":true,"service":"cine-tides-api","version":"1.0.0"});case strings.HasSuffix(r.URL.Path,"/recommend"):json.NewEncoder(w).Encode(response{"items":[]any{},"source":"local-open-catalog","note":"Recommendations are computed from the client catalog."});default:json.NewEncoder(w).Encode(response{"service":"cine-tides-api","routes":[]string{"/api/health","/api/recommend"}})}}