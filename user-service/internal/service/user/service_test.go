package user

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/Lama189/ecommerce-platform/user-service/internal/domain"
)

type mockRepo struct {
	users   map[int64]*domain.User
	nextID  int64
	byName  map[string]*domain.User
	byEmail map[string]*domain.User
}

func newMockRepo() *mockRepo {
	return &mockRepo{
		users:   make(map[int64]*domain.User),
		nextID:  1,
		byName:  make(map[string]*domain.User),
		byEmail: make(map[string]*domain.User),
	}
}

func (m *mockRepo) Create(_ context.Context, u *domain.User) error {
	u.ID = m.nextID
	m.nextID++
	u.CreatedAt = time.Now().UTC()
	u.UpdatedAt = u.CreatedAt
	cp := *u
	m.users[u.ID] = &cp
	m.byName[u.Username] = &cp
	m.byEmail[u.Email] = &cp
	return nil
}

func (m *mockRepo) GetByID(_ context.Context, id int64) (*domain.User, error) {
	u, ok := m.users[id]
	if !ok {
		return nil, domain.ErrUserNotFound
	}
	cp := *u
	return &cp, nil
}

func (m *mockRepo) GetByUsername(_ context.Context, username string) (*domain.User, error) {
	u, ok := m.byName[username]
	if !ok {
		return nil, domain.ErrUserNotFound
	}
	cp := *u
	return &cp, nil
}

func (m *mockRepo) List(_ context.Context, limit, offset int) ([]*domain.User, int64, error) {
	all := make([]*domain.User, 0, len(m.users))
	for _, u := range m.users {
		cp := *u
		all = append(all, &cp)
	}
	if offset >= len(all) {
		return []*domain.User{}, int64(len(all)), nil
	}
	end := offset + limit
	if end > len(all) {
		end = len(all)
	}
	return all[offset:end], int64(len(all)), nil
}

func (m *mockRepo) Update(_ context.Context, u *domain.User) error {
	if _, ok := m.users[u.ID]; !ok {
		return domain.ErrUserNotFound
	}
	u.UpdatedAt = time.Now().UTC()
	cp := *u
	m.users[u.ID] = &cp
	m.byName[u.Username] = &cp
	m.byEmail[u.Email] = &cp
	return nil
}

func (m *mockRepo) ExistsByUsername(_ context.Context, username string) (bool, error) {
	_, ok := m.byName[username]
	return ok, nil
}

func (m *mockRepo) ExistsByEmail(_ context.Context, email string) (bool, error) {
	_, ok := m.byEmail[email]
	return ok, nil
}

func TestUserService_CreateUpdateAndRole(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo, slog.New(slog.NewTextHandler(io.Discard, nil)))
	ctx := context.Background()

	created, err := svc.CreateUser(ctx, RegisterRequest{
		Fullname: "Alice Smith",
		Email:    "ALICE@EXAMPLE.COM",
		Username: "alice",
		Password: "password123",
	})
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}
	if created.Email != "alice@example.com" || created.Role != "user" || !created.Active {
		t.Fatalf("unexpected created user: %+v", created)
	}

	_, err = svc.CreateUser(ctx, RegisterRequest{
		Fullname: "Another",
		Email:    "other@example.com",
		Username: "alice",
		Password: "password123",
	})
	if !errors.Is(err, domain.ErrUserAlreadyExists) {
		t.Fatalf("expected ErrUserAlreadyExists, got %v", err)
	}

	updatedRole, err := svc.ChangeUserRole(ctx, created.ID, ChangeRoleRequest{Role: "admin"})
	if err != nil {
		t.Fatalf("ChangeUserRole: %v", err)
	}
	if updatedRole.Role != "admin" {
		t.Fatalf("expected role admin, got %s", updatedRole.Role)
	}

	_, err = svc.GetUserByID(ctx, 999)
	if !errors.Is(err, domain.ErrUserNotFound) {
		t.Fatalf("expected ErrUserNotFound, got %v", err)
	}
}
