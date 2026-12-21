package kindle_test

import (
	"context"
	"testing"

	"github.com/ahobsonsayers/abs-tract/kindle"
	"github.com/samber/lo"
	"github.com/stretchr/testify/require"
)

const (
	TheHobbitTitle  = "The Hobbit"
	TheHobbitAuthor = "J. R. R. Tolkien"
)

func TestSearchBook(t *testing.T) {
	t.Skip("Fails in CI")

	countries := []string{"au", "ca", "de", "es", "fr", "in", "it", "jp", "uk", "us"}
	for _, country := range countries {
		t.Run(country, func(t *testing.T) {
			client, err := kindle.NewClient(lo.ToPtr(country))
			require.NoError(t, err)

			books, err := client.Search(
				context.Background(),
				TheHobbitTitle,
				lo.ToPtr(TheHobbitAuthor),
			)
			require.NoError(t, err)
			require.NotEmpty(t, books)
		})
	}
}
