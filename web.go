package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

const port = 14160

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, pageHTML)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]any{"ok": true, "agente": "ara1416", "porta": port})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		out, _ := Monitor(MonitorInput{Readings: DemoReadings})
		writeJSON(w, 200, out)
	})
	mux.HandleFunc("/api/monitor", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, 405, map[string]any{"error": "POST only"})
			return
		}
		var in MonitorInput
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			writeJSON(w, 400, map[string]any{"error": err.Error()})
			return
		}
		out, err := Monitor(in)
		if err != nil {
			writeJSON(w, 400, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, 200, out)
	})
	return mux
}

func serve() error {
	fmt.Printf("ARA 1416 at http://127.0.0.1:%d\n", port)
	return http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", port), handler())
}
