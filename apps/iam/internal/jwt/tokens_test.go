package jwt

import (
	"testing"
	"time"

	"architecture-pro-warmhouse/apps/iam/internal/model"
)

func TestManagerIssueValidate(t *testing.T) {
	manager := NewManager("secret")
	user := model.User{
		ID:        "00000000-0000-4000-8000-000000000001",
		TenantID:  "00000000-0000-4000-8000-000000000002",
		Email:     "user@example.com",
		CreatedAt: time.Date(2026, 6, 3, 12, 0, 0, 0, time.UTC),
	}

	token, _, err := manager.Issue(user, time.Minute, "access")
	if err != nil {
		t.Fatalf("Issue() error = %v", err)
	}

	claims, err := manager.Validate(token, "access")
	if err != nil {
		t.Fatalf("Validate() error = %v", err)
	}
	if claims.ID != user.ID || claims.TenantID != user.TenantID || claims.Email != user.Email {
		t.Fatalf("claims = %+v, want user %+v", claims, user)
	}
}

func TestManagerValidateRejectsTokenType(t *testing.T) {
	manager := NewManager("secret")
	user := model.User{ID: "user-id", TenantID: "tenant-id", Email: "user@example.com", CreatedAt: time.Now()}

	token, _, err := manager.Issue(user, time.Minute, "refresh")
	if err != nil {
		t.Fatalf("Issue() error = %v", err)
	}
	if _, err := manager.Validate(token, "access"); err == nil {
		t.Fatal("Validate() error = nil, want token type error")
	}
}
