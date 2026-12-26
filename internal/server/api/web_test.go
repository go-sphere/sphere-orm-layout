package api

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/go-sphere/sphere-orm-layout/internal/pkg/database"
	"github.com/go-sphere/sphere-orm-layout/internal/pkg/httpsrv"
	"github.com/go-sphere/sphere-orm-layout/internal/service/api"
	"github.com/go-sphere/sphere/server/auth/jwtauth"
	"github.com/go-sphere/sphere/utils/secure"
)

const testJWTSecret = "test-jwt-secret"

// startTestWeb assembles and starts the server as the app does and returns its
// base URL once it answers requests.
func startTestWeb(t *testing.T, service *api.Service) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := listener.Addr().String()
	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}

	web := NewWebServer(Config{
		JWT:  testJWTSecret,
		HTTP: HTTPConfig{Address: address},
	}, service)
	startErr := make(chan error, 1)
	go func() {
		startErr <- web.Start(context.Background())
	}()
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = web.Stop(ctx)
		select {
		case err := <-startErr:
			if err != nil && !errors.Is(err, http.ErrServerClosed) {
				t.Errorf("server start: %v", err)
			}
		case <-time.After(2 * time.Second):
			t.Error("server did not stop")
		}
	})

	deadline := time.Now().Add(2 * time.Second)
	for {
		conn, err := net.DialTimeout("tcp", address, 100*time.Millisecond)
		if err == nil {
			_ = conn.Close()
			return "http://" + address
		}
		select {
		case err := <-startErr:
			t.Fatalf("server start: %v", err)
		default:
		}
		if time.Now().After(deadline) {
			t.Fatalf("server did not accept connections: %v", err)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func newTestToken(t *testing.T) string {
	t.Helper()
	token, err := jwtauth.NewJwtAuth[jwtauth.RBACClaims[int64]](testJWTSecret).GenerateToken(
		t.Context(),
		jwtauth.NewRBACClaims[int64](1, "admin", nil, time.Now().Add(time.Hour)),
	)
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}
	return token
}

func TestAdminRoutesRequireJWT(t *testing.T) {
	baseURL := startTestWeb(t, nil)
	client := &http.Client{Timeout: time.Second}
	response, err := client.Get(baseURL + "/api/admin/list?page_size=10")
	if err != nil {
		t.Fatalf("GET /api/admin/list: %v", err)
	}
	if err := response.Body.Close(); err != nil {
		t.Fatalf("close response body: %v", err)
	}
	if response.StatusCode != http.StatusUnauthorized {
		t.Fatalf("unauthenticated admin request status = %d, want %d", response.StatusCode, http.StatusUnauthorized)
	}
}

func TestOversizedBodyIsRejectedWith413(t *testing.T) {
	baseURL := startTestWeb(t, nil)
	token := newTestToken(t)

	body := `{"admin":{"username":"` + strings.Repeat("a", int(httpsrv.DefaultMaxBodyBytes)) + `"}}`
	request, err := http.NewRequest(http.MethodPost, baseURL+"/api/admin/create", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Authorization", "Bearer "+token)
	// The server answers 413 from the declared Content-Length without reading
	// the body, then closes the connection. Waiting for that answer
	// (Expect: 100-continue) keeps the client from streaming a body the server
	// will not read, which would race the close and fail as a connection reset.
	request.Header.Set("Expect", "100-continue")
	transport := &http.Transport{ExpectContinueTimeout: time.Second}
	defer transport.CloseIdleConnections()
	response, err := (&http.Client{Timeout: 3 * time.Second, Transport: transport}).Do(request)
	if err != nil {
		t.Fatalf("POST /api/admin/create: %v", err)
	}
	if err := response.Body.Close(); err != nil {
		t.Fatalf("close response body: %v", err)
	}
	if response.StatusCode != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want %d", response.StatusCode, http.StatusRequestEntityTooLarge)
	}
}

func TestPasswordIsAcceptedAndNotReturned(t *testing.T) {
	client, err := database.NewDatabase(database.Config{Location: filepath.Join(t.TempDir(), "test.sqlite3")})
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() { _ = client.Close() })
	if err := client.Migrate(t.Context()); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	baseURL := startTestWeb(t, api.NewService(client))
	token := newTestToken(t)

	for _, call := range []struct{ method, path, body string }{
		{http.MethodPost, "/api/admin/create", `{"admin":{"name":"alice","password":"InitialPassword#1"}}`},
		{http.MethodPost, "/api/admin/update", `{"admin":{"id":1,"name":"alice","password":"NewPassword#2"}}`},
		{http.MethodGet, "/api/admin/detail/1", ""},
		{http.MethodGet, "/api/admin/list", ""},
	} {
		request, err := http.NewRequest(call.method, baseURL+call.path, strings.NewReader(call.body))
		if err != nil {
			t.Fatal(err)
		}
		request.Header.Set("Content-Type", "application/json")
		request.Header.Set("Authorization", "Bearer "+token)
		response, err := http.DefaultClient.Do(request)
		if err != nil {
			t.Fatalf("%s: %v", call.path, err)
		}
		body, err := io.ReadAll(response.Body)
		_ = response.Body.Close()
		if err != nil {
			t.Fatalf("%s: read body: %v", call.path, err)
		}
		if response.StatusCode != http.StatusOK || !strings.Contains(string(body), "alice") {
			t.Errorf("%s: status = %d, body = %s", call.path, response.StatusCode, body)
		}
		if strings.Contains(string(body), "password") {
			t.Errorf("%s: the response contains the password: %s", call.path, body)
		}
	}

	stored, err := client.Admin.Get(t.Context(), 1)
	if err != nil {
		t.Fatalf("reload admin: %v", err)
	}
	if !secure.IsPasswordMatch("NewPassword#2", stored.Password) {
		t.Error("the new password was not stored")
	}
}
