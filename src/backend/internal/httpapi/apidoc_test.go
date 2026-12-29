package httpapi

import (
	"net/http"
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"
)

var docRoute = regexp.MustCompile(`(?m)^### (GET|POST|PUT|PATCH|DELETE) (/\S*)$`)

func TestAPIDocMatchesRouter(t *testing.T) {
	doc, err := os.ReadFile("../../docs/api.md")
	if err != nil {
		t.Fatalf("read api doc: %v", err)
	}
	documented := map[string][]string{}
	for _, m := range docRoute.FindAllStringSubmatch(string(doc), -1) {
		documented[m[2]] = append(documented[m[2]], m[1])
	}
	if len(documented) == 0 {
		t.Fatal("no routes found in api doc")
	}

	h := newTestRouter()
	operations := 0
	for path, methods := range documented {
		sort.Strings(methods)
		operations += len(methods)
		rec := send(t, h, http.MethodPatch, strings.ReplaceAll(path, "{id}", "x"), guestA, "")
		if rec.Code != http.StatusMethodNotAllowed {
			t.Fatalf("%s: route is documented but the router answers %d", path, rec.Code)
		}
		if got, want := rec.Header().Get("Allow"), strings.Join(methods, ", "); got != want {
			t.Fatalf("%s: router allows %q, doc lists %q", path, got, want)
		}
	}
	if operations != 15 {
		t.Fatalf("doc lists %d operations, router has 15", operations)
	}
}
