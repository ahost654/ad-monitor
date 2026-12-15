package httpapi

import (
	"context"

	"adtrafficmonitor/internal/app"
)

type userKey struct{}

func contextWithUser(ctx context.Context, user app.User) context.Context {
	return context.WithValue(ctx, userKey{}, user)
}

func currentUser(r interface{ Context() context.Context }) app.User {
	user, _ := r.Context().Value(userKey{}).(app.User)
	return user
}
