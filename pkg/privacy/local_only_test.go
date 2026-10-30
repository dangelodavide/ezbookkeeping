package privacy

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/mayswind/ezbookkeeping/pkg/httpclient"
)

func TestOutboundHTTPBlockedBeforeDNS(t *testing.T) {
	previous, previousClient := http.DefaultTransport, http.DefaultClient.Transport
	t.Cleanup(func() { http.DefaultTransport, http.DefaultClient.Transport = previous, previousClient })
	DisableOutboundHTTP()
	for _, proxy := range []string{"none", "system", "http://proxy.invalid:8080"} {
		client := httpclient.NewHttpClient(1000, proxy, false, "test", false, nil)
		for _, target := range []string{"http://external.invalid/private", "https://external.invalid/private", "http://127.0.0.1:1/private"} {
			response, err := client.Get(target)
			if response != nil || !errors.Is(err, ErrOutboundDisabled) {
				t.Fatalf("%s with proxy %s: expected privacy denial, got %v", target, proxy, err)
			}
		}
	}
	_, err := http.Get("https://external.invalid/")
	if !errors.Is(err, ErrOutboundDisabled) {
		t.Fatalf("default client bypassed privacy denial: %v", err)
	}
}

func TestLocalOnlyMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(LocalOnlyMiddleware())
	router.GET("/", func(c *gin.Context) { c.Status(http.StatusOK) })
	for _, tc := range []struct {
		host, origin string
		status       int
	}{
		{"127.0.0.1:8080", "", 200},
		{"localhost:8080", "http://localhost:8081", 200},
		{"[::1]:8080", "http://[::1]:8081", 200},
		{"attacker.invalid:8080", "", 403},
		{"127.0.0.1:8080", "https://attacker.invalid", 403},
		{"127.0.0.1:8080", "null", 403},
		{"192.168.1.10:8080", "", 403},
	} {
		req := httptest.NewRequest("GET", "http://"+tc.host+"/", nil)
		req.Header.Set("Origin", tc.origin)
		response := httptest.NewRecorder()
		router.ServeHTTP(response, req)
		if response.Code != tc.status {
			t.Fatalf("host=%s origin=%s: got %d", tc.host, tc.origin, response.Code)
		}
		if tc.status == 200 && (response.Header().Get("Content-Security-Policy") == "" || response.Header().Get("Referrer-Policy") != "no-referrer") {
			t.Fatal("missing privacy headers")
		}
	}
}
