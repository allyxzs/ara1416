package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "\"agente\":\"ara1416\"") {
		t.Fatalf("health: %d %s", rec.Code, rec.Body.String())
	}
}
func TestDemoEndpoint(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "dynamic_pressure_npa") {
		t.Fatalf("demo: %d", rec.Code)
	}
}
func dictKeys(lang string) map[string]bool {
	re := regexp.MustCompile(lang + ": \\{([\\s\\S]*?)\\n\\},")
	block := re.FindStringSubmatch(pageHTML)[1]
	keys := map[string]bool{}
	for _, m := range regexp.MustCompile(`"(\w+)":`).FindAllStringSubmatch(block, -1) {
		keys[m[1]] = true
	}
	return keys
}
func TestI18nSameKeys(t *testing.T) {
	en, pt, es := dictKeys("en"), dictKeys("pt"), dictKeys("es")
	if len(en) != len(pt) || len(en) != len(es) {
		t.Fatalf("key counts %d %d %d", len(en), len(pt), len(es))
	}
	for k := range en {
		if !pt[k] || !es[k] {
			t.Fatalf("missing key %s", k)
		}
	}
	for _, token := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "localStorage", "ara1416-lang"} {
		if !strings.Contains(pageHTML, token) {
			t.Fatalf("missing %s", token)
		}
	}
}
func TestReadmesLink(t *testing.T) {
	for _, name := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		data, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		for _, other := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
			if !strings.Contains(string(data), other) {
				t.Fatalf("%s missing link %s", name, other)
			}
		}
	}
}
