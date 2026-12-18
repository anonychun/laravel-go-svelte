package feature_test

import (
	"testing"

	laravel "go.laravel.com"

	"app/tests"
)

func TestTheWelcomePageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().AssertInertia("Welcome").AssertProp("laravelVersion", laravel.Version)
}

func TestMissingPagesRenderTheErrorPage(t *testing.T) {
	client := tests.New(t)

	client.Get("/missing").
		AssertNotFound().
		AssertInertia("Error").
		AssertProp("error.status", 404).
		AssertProp("error.message", "Not Found")
}
