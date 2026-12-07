package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

// call sends one request through a guarded router and returns the response and
// whether the request reached the API handler.
func call(method, host string, headers map[string]string) (*httptest.ResponseRecorder, bool) {
	gin.SetMode(gin.TestMode)
	reached := false
	router := gin.New()
	Protect(router, 8081)
	router.GET("/api/v0/quit", func(c *gin.Context) { reached = true })
	router.GET("/", func(c *gin.Context) { reached = true })

	path := "/api/v0/quit"
	if headers["path"] != "" {
		path = headers["path"]
	}
	req := httptest.NewRequest(method, path, nil)
	req.Host = host
	for name, value := range headers {
		if name != "path" {
			req.Header.Set(name, value)
		}
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec, reached
}

func TestUIOriginsAreAllowed(t *testing.T) {
	for _, origin := range []string{
		"http://skypier.localhost:8081",
		"http://localhost:8081",
		"http://127.0.0.1:8081",
	} {
		rec, reached := call(http.MethodGet, "127.0.0.1:8081", map[string]string{"Origin": origin})
		if !reached {
			t.Errorf("origin %s: request blocked with status %d", origin, rec.Code)
		}
		// When the origin differs from the Host, the browser needs it echoed back.
		if got := rec.Header().Get("Access-Control-Allow-Origin"); origin != "http://127.0.0.1:8081" && got != origin {
			t.Errorf("origin %s: Access-Control-Allow-Origin = %q", origin, got)
		}
	}
}

func TestOtherOriginsAreRejected(t *testing.T) {
	for _, origin := range []string{
		"https://evil.example",
		"http://localhost:3000",
		"http://skypier.localhost.evil.example:8081",
		"null",
	} {
		rec, reached := call(http.MethodGet, "127.0.0.1:8081", map[string]string{"Origin": origin})
		if reached || rec.Code != http.StatusForbidden {
			t.Errorf("origin %s: reached=%v status=%d, want 403", origin, reached, rec.Code)
		}
	}
}

func TestPreflightFromUIAllowsJSON(t *testing.T) {
	rec, _ := call(http.MethodOptions, "127.0.0.1:8081", map[string]string{
		"Origin":                         "http://skypier.localhost:8081",
		"Access-Control-Request-Method":  "POST",
		"Access-Control-Request-Headers": "content-type",
	})
	if rec.Code != http.StatusNoContent {
		t.Fatalf("preflight status = %d, want 204", rec.Code)
	}
	if got := rec.Header().Get("Access-Control-Allow-Headers"); !strings.Contains(strings.ToLower(got), "content-type") {
		t.Errorf("Access-Control-Allow-Headers = %q, want Content-Type", got)
	}
}

// A DNS rebinding site reaches the API under its own host name.
func TestUnknownHostIsRejected(t *testing.T) {
	for _, host := range []string{"evil.example:8081", "192.168.1.20:8081", "localhost:9999"} {
		rec, reached := call(http.MethodGet, host, nil)
		if reached || rec.Code != http.StatusForbidden {
			t.Errorf("host %s: reached=%v status=%d, want 403", host, reached, rec.Code)
		}
	}
}

// Image tags and no-cors fetches send no Origin, only Fetch Metadata.
func TestForeignRequestWithoutOriginIsRejected(t *testing.T) {
	for _, site := range []string{"cross-site", "same-site"} {
		rec, reached := call(http.MethodGet, "127.0.0.1:8081", map[string]string{"Sec-Fetch-Site": site})
		if reached || rec.Code != http.StatusForbidden {
			t.Errorf("%s: reached=%v status=%d, want 403", site, reached, rec.Code)
		}
	}
}

func TestDirectAndSameOriginRequestsAreAllowed(t *testing.T) {
	for _, site := range []string{"", "none", "same-origin"} {
		headers := map[string]string{}
		if site != "" {
			headers["Sec-Fetch-Site"] = site
		}
		if rec, reached := call(http.MethodGet, "localhost:8081", headers); !reached {
			t.Errorf("Sec-Fetch-Site %q: blocked with status %d", site, rec.Code)
		}
	}
}

func TestLinkFromAnotherSiteCanOpenTheUI(t *testing.T) {
	rec, reached := call(http.MethodGet, "skypier.localhost:8081", map[string]string{
		"path":           "/",
		"Sec-Fetch-Site": "cross-site",
	})
	if !reached {
		t.Errorf("UI page blocked with status %d", rec.Code)
	}
}
