package user

import (
	"context"

	"github.com/Lama189/ecommerce-platform/user-service/internal/domain"
)

// Repository defines persistence operations required by the user service.
type Repository interface {
	Create(ctx context.Context, user *domain.User) error
	GetByID(ctx context.Context, id int64) (*domain.User, error)
	GetByUsername(ctx context.Context, username string) (*domain.User, error)
	List(ctx context.Context, limit, offset int) ([]*domain.User, int64, error)
	Update(ctx context.Context, user *domain.User) error
	ExistsByUsername(ctx context.Context, username string) (bool, error)
	ExistsByEmail(ctx context.Context, email string) (bool, error)
}

// Service defines user management use cases.
type Service interface {
	CreateUser(ctx context.Context, req RegisterRequest) (*UserResponse, error)
	GetUsers(ctx context.Context, page, size int) (*UserPageResponse, error)
	GetUserByID(ctx context.Context, id int64) (*UserResponse, error)
	UpdateUser(ctx context.Context, id int64, req UpdateUserRequest) (*UserResponse, error)
	ChangeUserRole(ctx context.Context, id int64, req ChangeRoleRequest) (*UserResponse, error)
}
