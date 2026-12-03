package contextutil

import "context"

type ctxKey string

const (
	userIDKey    ctxKey = "user_id"
	userRolesKey ctxKey = "user_roles"
)

func WithUserID(ctx context.Context, userID int64) context.Context {
	return context.WithValue(ctx, userIDKey, userID)
}

func UserIDFromContext(ctx context.Context) (int64, bool) {
	v, ok := ctx.Value(userIDKey).(int64)
	return v, ok
}

func WithUserRoles(ctx context.Context, roles []string) context.Context {
	return context.WithValue(ctx, userRolesKey, roles)
}

func UserRolesFromContext(ctx context.Context) ([]string, bool) {
	v, ok := ctx.Value(userRolesKey).([]string)
	return v, ok
}
