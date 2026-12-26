package api

import (
	"context"
	"strings"

	"github.com/go-sphere/httpx"
	"github.com/go-sphere/protent"
	apiv1 "github.com/go-sphere/sphere-orm-layout/api/api/v1"
	"github.com/go-sphere/sphere-orm-layout/internal/pkg/conv"
	"github.com/go-sphere/sphere-orm-layout/internal/pkg/database/db/admin"
	"github.com/go-sphere/sphere/utils/secure"
)

var _ apiv1.AdminServiceHTTPServer = (*Service)(nil)

// adminError gives a missing row the error code of this API.
func adminError(err error) error {
	if protent.IsNotFound(err) {
		return apiv1.AdminError_ADMIN_ERROR_NOT_FOUND
	}
	return err
}

func hashPassword(password string) (string, error) {
	if len(password) < 8 || len(password) > 72 {
		return "", httpx.NewBadRequestError("password must be between 8 and 72 bytes")
	}
	return secure.CryptPassword(password)
}

func (s *Service) CreateAdmin(ctx context.Context, request *apiv1.CreateAdminRequest) (*apiv1.CreateAdminResponse, error) {
	if request.GetAdmin() == nil {
		return nil, httpx.NewBadRequestError("admin is required")
	}
	name := strings.TrimSpace(request.Admin.Name)
	if name == "" {
		return nil, httpx.NewBadRequestError("name is required")
	}
	hashed, err := hashPassword(request.Admin.Password)
	if err != nil {
		return nil, err
	}
	// SetAdmin never copies the id: the database assigns it.
	created, err := s.db.Admin.Create().
		SetAdmin(request.Admin).
		SetName(name).
		SetPassword(hashed).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return &apiv1.CreateAdminResponse{
		Admin: admin.Redact(created),
	}, nil
}

func (s *Service) DeleteAdmin(ctx context.Context, request *apiv1.DeleteAdminRequest) (*apiv1.DeleteAdminResponse, error) {
	if err := s.db.Admin.DeleteOneID(request.Id).Exec(ctx); err != nil {
		return nil, adminError(err)
	}
	return &apiv1.DeleteAdminResponse{}, nil
}

func (s *Service) GetAdmin(ctx context.Context, request *apiv1.GetAdminRequest) (*apiv1.GetAdminResponse, error) {
	found, err := s.db.Admin.Get(ctx, request.Id)
	if err != nil {
		return nil, adminError(err)
	}
	return &apiv1.GetAdminResponse{
		Admin: admin.Redact(found),
	}, nil
}

func (s *Service) ListAdmins(ctx context.Context, request *apiv1.ListAdminsRequest) (*apiv1.ListAdminsResponse, error) {
	query := s.db.Admin.Query()
	count, err := query.Count(ctx)
	if err != nil {
		return nil, err
	}
	page, size := conv.Page(count, int(request.PageSize))
	response := &apiv1.ListAdminsResponse{
		TotalSize: int64(count),
		TotalPage: int64(page),
	}
	if request.Page < 0 || request.Page >= int64(page) {
		return response, nil
	}
	admins, err := query.
		Order(admin.ById()).
		Limit(size).
		Offset(int(request.Page) * size).
		All(ctx)
	if err != nil {
		return nil, err
	}
	response.Admins = conv.Map(admins, admin.Redact)
	return response, nil
}

func (s *Service) UpdateAdmin(ctx context.Context, request *apiv1.UpdateAdminRequest) (*apiv1.UpdateAdminResponse, error) {
	if request.GetAdmin() == nil {
		return nil, httpx.NewBadRequestError("admin is required")
	}
	if request.Admin.Id <= 0 {
		return nil, httpx.NewBadRequestError("id must be positive")
	}
	name := strings.TrimSpace(request.Admin.Name)
	if name == "" {
		return nil, httpx.NewBadRequestError("name is required")
	}
	// SetAdmin skips an empty sensitive field, so without a new password the
	// stored one stays.
	update := s.db.Admin.UpdateOneID(request.Admin.Id).
		SetAdmin(request.Admin).
		SetName(name)
	if request.Admin.Password != "" {
		hashed, err := hashPassword(request.Admin.Password)
		if err != nil {
			return nil, err
		}
		update.SetPassword(hashed)
	}
	updated, err := update.Save(ctx)
	if err != nil {
		return nil, adminError(err)
	}
	return &apiv1.UpdateAdminResponse{
		Admin: admin.Redact(updated),
	}, nil
}
