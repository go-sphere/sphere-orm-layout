package api

import (
	"math"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-sphere/httpx"
	apiv1 "github.com/go-sphere/sphere-orm-layout/api/api/v1"
	"github.com/go-sphere/sphere-orm-layout/api/dbpb"
	"github.com/go-sphere/sphere-orm-layout/internal/pkg/database"
	"github.com/go-sphere/sphere-orm-layout/internal/pkg/database/db"
	"github.com/go-sphere/sphere/utils/secure"
)

func newTestDB(t *testing.T) *db.Client {
	t.Helper()
	client, err := database.NewDatabase(database.Config{Location: filepath.Join(t.TempDir(), "test.sqlite3")})
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() { _ = client.Close() })
	if err := client.Migrate(t.Context()); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return client
}

func TestGetAdminMissingIsNotFound(t *testing.T) {
	_, err := NewService(newTestDB(t)).GetAdmin(t.Context(), &apiv1.GetAdminRequest{Id: 999})
	if err == nil {
		t.Fatal("GetAdmin(missing) error = nil")
	}
	if _, status, _ := httpx.ParseError(err); status != http.StatusNotFound {
		t.Fatalf("GetAdmin(missing) status = %d, want %d (err = %v)", status, http.StatusNotFound, err)
	}
}

func TestAdminServiceCRUDValidationAndPagination(t *testing.T) {
	ctx := t.Context()
	client := newTestDB(t)
	svc := NewService(client)

	for _, tc := range []struct {
		name string
		req  *apiv1.CreateAdminRequest
	}{
		{name: "nil admin", req: &apiv1.CreateAdminRequest{}},
		{name: "empty name", req: &apiv1.CreateAdminRequest{Admin: &dbpb.Admin{Name: "   ", Password: "ValidPassword#1"}}},
		{name: "short password", req: &apiv1.CreateAdminRequest{Admin: &dbpb.Admin{Name: "alice", Password: "short"}}},
		{name: "over 72 byte password", req: &apiv1.CreateAdminRequest{Admin: &dbpb.Admin{Name: "alice", Password: strings.Repeat("a", 73)}}},
	} {
		_, err := svc.CreateAdmin(ctx, tc.req)
		if _, status, _ := httpx.ParseError(err); status != http.StatusBadRequest {
			t.Errorf("CreateAdmin(%s) status = %d (err=%v), want 400", tc.name, status, err)
		}
	}

	created, err := svc.CreateAdmin(ctx, &apiv1.CreateAdminRequest{
		Admin: &dbpb.Admin{
			Name:     " alice ",
			Email:    "alice@example.com",
			Role:     "viewer",
			Password: "InitialPassword#1",
		},
	})
	if err != nil {
		t.Fatalf("CreateAdmin() error = %v", err)
	}
	if created.Admin.Id <= 0 || created.Admin.Name != "alice" || created.Admin.Password != "" {
		t.Fatalf("unexpected created admin: %+v", created.Admin)
	}

	for _, tc := range []struct {
		name string
		req  *apiv1.UpdateAdminRequest
	}{
		{name: "nil admin", req: &apiv1.UpdateAdminRequest{}},
		{name: "zero id", req: &apiv1.UpdateAdminRequest{Admin: &dbpb.Admin{Id: 0, Name: "alice"}}},
		{name: "empty name", req: &apiv1.UpdateAdminRequest{Admin: &dbpb.Admin{Id: created.Admin.Id, Name: "  "}}},
		{name: "short password", req: &apiv1.UpdateAdminRequest{Admin: &dbpb.Admin{Id: created.Admin.Id, Name: "alice", Password: "short"}}},
		{name: "over 72 byte password", req: &apiv1.UpdateAdminRequest{Admin: &dbpb.Admin{Id: created.Admin.Id, Name: "alice", Password: strings.Repeat("a", 73)}}},
	} {
		_, err := svc.UpdateAdmin(ctx, tc.req)
		if _, status, _ := httpx.ParseError(err); status != http.StatusBadRequest {
			t.Errorf("UpdateAdmin(%s) status = %d (err=%v), want 400", tc.name, status, err)
		}
	}

	updated, err := svc.UpdateAdmin(ctx, &apiv1.UpdateAdminRequest{
		Admin: &dbpb.Admin{
			Id:       created.Admin.Id,
			Name:     "alice-updated",
			Email:    "alice2@example.com",
			Role:     "admin",
			Password: "NewPassword#2",
		},
	})
	if err != nil {
		t.Fatalf("UpdateAdmin() error = %v", err)
	}
	if updated.Admin.Name != "alice-updated" || updated.Admin.Email != "alice2@example.com" || updated.Admin.Role != "admin" || updated.Admin.Password != "" {
		t.Fatalf("unexpected updated admin: %+v", updated.Admin)
	}

	persisted, err := client.Admin.Get(ctx, created.Admin.Id)
	if err != nil {
		t.Fatalf("reload updated admin: %v", err)
	}
	if !secure.IsPasswordMatch("NewPassword#2", persisted.Password) {
		t.Fatal("UpdateAdmin did not persist new password hash")
	}

	// Empty password on update keeps the existing hash.
	if _, err := svc.UpdateAdmin(ctx, &apiv1.UpdateAdminRequest{
		Admin: &dbpb.Admin{Id: created.Admin.Id, Name: "alice-keep", Email: "alice2@example.com", Role: "editor"},
	}); err != nil {
		t.Fatalf("UpdateAdmin(empty password) error = %v", err)
	}
	persisted, err = client.Admin.Get(ctx, created.Admin.Id)
	if err != nil {
		t.Fatalf("reload admin: %v", err)
	}
	if persisted.Role != "editor" || !secure.IsPasswordMatch("NewPassword#2", persisted.Password) {
		t.Fatalf("unexpected persisted admin after role-only update: role=%q", persisted.Role)
	}

	listed, err := svc.ListAdmins(ctx, &apiv1.ListAdminsRequest{Page: 0, PageSize: 9999})
	if err != nil {
		t.Fatalf("ListAdmins() error = %v", err)
	}
	if len(listed.Admins) != 1 || listed.Admins[0].Password != "" {
		t.Fatalf("unexpected ListAdmins response: %+v", listed.Admins)
	}

	outOfRange, err := svc.ListAdmins(ctx, &apiv1.ListAdminsRequest{Page: math.MaxInt64, PageSize: 10})
	if err != nil {
		t.Fatalf("ListAdmins(out of range) error = %v", err)
	}
	if len(outOfRange.Admins) != 0 || outOfRange.TotalSize != 1 {
		t.Fatalf("unexpected out-of-range ListAdmins response: %+v", outOfRange)
	}
}

func TestNewDatabaseCreatesSQLiteDir(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "nested", "db")
	client, err := database.NewDatabase(database.Config{Location: filepath.Join(dir, "app.sqlite3")})
	if err != nil {
		t.Fatalf("NewDatabase() error = %v", err)
	}
	t.Cleanup(func() { _ = client.Close() })
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		t.Fatalf("expected dir %s to be created, err=%v", dir, err)
	}
}
