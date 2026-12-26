// The generated api packages import respond, so this test is outside of it.
package respond_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-sphere/httpx"
	apiv1 "github.com/go-sphere/sphere-orm-layout/api/api/v1"
	"github.com/go-sphere/sphere-orm-layout/api/dbpb"
	"github.com/go-sphere/sphere-orm-layout/internal/pkg/httpsrv"
	"github.com/go-sphere/sphere-orm-layout/internal/pkg/respond"
	"github.com/go-sphere/sphere/server/httpz"
)

const secret = "$2a$10$stored-hash"

// get serves handler on the engine of this layout and returns the body.
func get(t *testing.T, handler httpx.Handler) string {
	t.Helper()
	engine := httpsrv.NewServer("test", "127.0.0.1:0", httpsrv.Options{})
	engine.Group("/").Handle(http.MethodGet, "/", handler)
	requester, ok := httpx.AsTestRequester(engine)
	if !ok {
		t.Fatalf("%T does not serve in-process requests", engine)
	}
	response, err := requester.Do(httptest.NewRequest(http.MethodGet, "/", nil))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	var body strings.Builder
	if err := response.Write(&body); err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != http.StatusOK || !strings.Contains(body.String(), "alice") {
		t.Fatalf("unexpected response: %s", body.String())
	}
	return body.String()
}

func TestResponsesHaveNoSensitiveFields(t *testing.T) {
	// The handlers return this message as it is, as one from a cache would be.
	shared := &dbpb.Admin{Id: 1, Name: "alice", Password: secret}

	for name, handler := range map[string]httpx.Handler{
		"json": respond.WithJson(func(httpx.Context) (*apiv1.GetAdminResponse, error) {
			return &apiv1.GetAdminResponse{Admin: shared}, nil
		}),
		"json list": respond.WithJson(func(httpx.Context) (*apiv1.ListAdminsResponse, error) {
			return &apiv1.ListAdminsResponse{Admins: []*dbpb.Admin{shared}}, nil
		}),
		"sse": respond.WithSSE(func(httpx.Context) (httpz.SSEStream[*apiv1.GetAdminResponse], error) {
			return func(send func(*apiv1.GetAdminResponse) error) error {
				return send(&apiv1.GetAdminResponse{Admin: shared})
			}, nil
		}),
	} {
		t.Run(name, func(t *testing.T) {
			if body := get(t, handler); strings.Contains(body, secret) {
				t.Errorf("the response contains the password: %s", body)
			}
			if shared.Password != secret {
				t.Error("the message of the handler was changed")
			}
		})
	}
}
