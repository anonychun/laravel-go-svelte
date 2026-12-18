package feature_test

import (
	"testing"
	"time"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/session"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestUsersReceiveUUIDv7AndPersistDatabaseSessions(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	if user.ID == uuid.Nil() || user.ID[6]>>4 != 7 {
		t.Fatalf("user.ID = %v (version %d), want non-nil UUIDv7", user.ID, user.ID[6]>>4)
	}

	found, err := model.Find[models.User](client.Context(), user.AuthIdentifier())
	if err != nil {
		t.Fatalf("model.Find failed: %v", err)
	}
	if found.ID != user.ID {
		t.Fatalf("found.ID = %v, want %v", found.ID, user.ID)
	}

	store := session.NewDatabaseStore(db.From(client.Context()), "sessions", time.Hour)
	err = store.Write(client.Context(), "test-session-id", []byte(`{}`), session.Write{
		UserID: user.AuthIdentifier(),
	})
	if err != nil {
		t.Fatalf("session store.Write failed: %v", err)
	}

	client.AssertDatabaseHas("sessions", db.Values{
		"id":      "test-session-id",
		"user_id": user.ID,
	})
}
