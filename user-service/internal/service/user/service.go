package user

import (
	"context"
	"fmt"
	"log/slog"
	"net/mail"
	"strings"

	"github.com/Lama189/ecommerce-platform/user-service/internal/domain"
	"golang.org/x/crypto/bcrypt"
)

const (
	defaultPageSize = 20
	maxPageSize     = 100
)

type service struct {
	repo   Repository
	logger *slog.Logger
}

// NewService creates a new user service.
func NewService(repo Repository, logger *slog.Logger) Service {
	if logger == nil {
		logger = slog.Default()
	}
	return &service{
		repo:   repo,
		logger: logger,
	}
}

func (s *service) CreateUser(ctx context.Context, req RegisterRequest) (*UserResponse, error) {
	if err := validateRegisterRequest(&req); err != nil {
		return nil, err
	}

	if err := s.ensureUsernameAvailable(ctx, req.Username); err != nil {
		return nil, err
	}
	if err := s.ensureEmailAvailable(ctx, req.Email); err != nil {
		return nil, err
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	u := &domain.User{
		Fullname: req.Fullname,
		Email:    req.Email,
		Username: req.Username,
		Password: string(hashed),
		Role:     domain.RoleUser,
		Active:   true,
	}
	u.NormalizeEmail()

	if err := s.repo.Create(ctx, u); err != nil {
		return nil, err
	}

	s.logger.InfoContext(ctx, "user created", slog.Int64("user_id", u.ID), slog.String("username", u.Username))
	return toUserResponse(u), nil
}

func (s *service) GetUsers(ctx context.Context, page, size int) (*UserPageResponse, error) {
	if page < 0 {
		page = 0
	}
	if size <= 0 {
		size = defaultPageSize
	}
	if size > maxPageSize {
		size = maxPageSize
	}

	offset := page * size
	users, total, err := s.repo.List(ctx, size, offset)
	if err != nil {
		return nil, err
	}

	items := make([]*UserResponse, 0, len(users))
	for _, u := range users {
		items = append(items, toUserResponse(u))
	}

	totalPages := int((total + int64(size) - 1) / int64(size))
	return &UserPageResponse{
		Content:       items,
		Page:          page,
		Size:          size,
		TotalElements: total,
		TotalPages:    totalPages,
	}, nil
}

func (s *service) GetUserByID(ctx context.Context, id int64) (*UserResponse, error) {
	u, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return toUserResponse(u), nil
}

func (s *service) UpdateUser(ctx context.Context, id int64, req UpdateUserRequest) (*UserResponse, error) {
	u, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.Username != nil {
		username := strings.TrimSpace(*req.Username)
		if len(username) < 3 || len(username) > 32 {
			return nil, fmt.Errorf("%w: username must be 3..32 characters", domain.ErrInvalidInput)
		}
		if !strings.EqualFold(username, u.Username) {
			if err := s.ensureUsernameAvailable(ctx, username); err != nil {
				return nil, err
			}
			u.Username = username
		}
	}

	if req.Email != nil {
		email := strings.ToLower(strings.TrimSpace(*req.Email))
		if _, err := mail.ParseAddress(email); err != nil {
			return nil, fmt.Errorf("%w: invalid email address", domain.ErrInvalidInput)
		}
		if !strings.EqualFold(email, u.Email) {
			if err := s.ensureEmailAvailable(ctx, email); err != nil {
				return nil, err
			}
			u.Email = email
		}
	}

	if req.Fullname != nil {
		fullname := strings.TrimSpace(*req.Fullname)
		if fullname == "" || len(fullname) > 128 {
			return nil, fmt.Errorf("%w: fullname must be 1..128 characters", domain.ErrInvalidInput)
		}
		u.Fullname = fullname
	}

	if req.Password != nil {
		if len(*req.Password) < 6 {
			return nil, fmt.Errorf("%w: password must be at least 6 characters", domain.ErrInvalidInput)
		}
		hashed, err := bcrypt.GenerateFromPassword([]byte(*req.Password), bcrypt.DefaultCost)
		if err != nil {
			return nil, fmt.Errorf("hash password: %w", err)
		}
		u.Password = string(hashed)
	}

	if req.Role != nil {
		role, err := domain.ParseRole(*req.Role)
		if err != nil {
			return nil, err
		}
		u.Role = role
	}

	if req.Active != nil {
		u.Active = *req.Active
	}

	if err := s.repo.Update(ctx, u); err != nil {
		return nil, err
	}

	s.logger.InfoContext(ctx, "user updated", slog.Int64("user_id", u.ID))
	return toUserResponse(u), nil
}

func (s *service) ChangeUserRole(ctx context.Context, id int64, req ChangeRoleRequest) (*UserResponse, error) {
	role, err := domain.ParseRole(req.Role)
	if err != nil {
		return nil, err
	}

	u, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	u.Role = role
	if err := s.repo.Update(ctx, u); err != nil {
		return nil, err
	}

	s.logger.InfoContext(ctx, "user role changed", slog.Int64("user_id", u.ID), slog.String("role", u.Role.String()))
	return toUserResponse(u), nil
}

func (s *service) ensureUsernameAvailable(ctx context.Context, username string) error {
	exists, err := s.repo.ExistsByUsername(ctx, username)
	if err != nil {
		return err
	}
	if exists {
		return fmt.Errorf("%w: username %q is already taken", domain.ErrUserAlreadyExists, username)
	}
	return nil
}

func (s *service) ensureEmailAvailable(ctx context.Context, email string) error {
	exists, err := s.repo.ExistsByEmail(ctx, email)
	if err != nil {
		return err
	}
	if exists {
		return fmt.Errorf("%w: email %q is already taken", domain.ErrUserAlreadyExists, email)
	}
	return nil
}

func validateRegisterRequest(req *RegisterRequest) error {
	req.Fullname = strings.TrimSpace(req.Fullname)
	req.Username = strings.TrimSpace(req.Username)
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))

	if req.Fullname == "" || len(req.Fullname) > 128 {
		return fmt.Errorf("%w: fullname must be 1..128 characters", domain.ErrInvalidInput)
	}
	if len(req.Username) < 3 || len(req.Username) > 32 {
		return fmt.Errorf("%w: username must be 3..32 characters", domain.ErrInvalidInput)
	}
	if _, err := mail.ParseAddress(req.Email); err != nil || len(req.Email) > 64 {
		return fmt.Errorf("%w: invalid email address", domain.ErrInvalidInput)
	}
	if len(req.Password) < 6 {
		return fmt.Errorf("%w: password must be at least 6 characters", domain.ErrInvalidInput)
	}
	return nil
}
