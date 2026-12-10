package feature_test

import (
	"context"
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func setFile(t *testing.T, ctx context.Context, file *models.File, name, mimeType string) {
	t.Helper()

	if err := model.Update(ctx, file, db.Values{"original_name": name, "mime_type": mimeType}); err != nil {
		t.Fatal(err)
	}
}

func TestFileListingIsScopedToLocationAndFiltered(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	user := client.Create(factories.User)
	other := client.Create(factories.User)
	client = client.ActingAs(&user)

	root := client.Create(factories.Folder.For("user", user))
	child := client.Create(factories.Folder.State(factories.InParent(root)))

	rootFile := client.Create(factories.File.For("user", user))
	setFile(t, ctx, &rootFile, "Quarterly Report.pdf", "application/pdf")

	childImage := client.Create(factories.File.State(factories.InFolder(child)))
	setFile(t, ctx, &childImage, "Holiday Photo.png", "image/png")

	childDoc := client.Create(factories.File.State(factories.InFolder(child)))
	setFile(t, ctx, &childDoc, "Contract.pdf", "application/pdf")

	otherFile := client.Create(factories.File.For("user", other))
	setFile(t, ctx, &otherFile, "Quarterly Report.pdf", "application/pdf")

	client.Get("/files").
		AssertOK().
		AssertJSONPath("total", 1).
		AssertJSONPath("data.0.id", rootFile.ID)

	client.Get("/files?folder_id="+strconv.FormatInt(child.ID, 10)).
		AssertOK().
		AssertJSONPath("total", 2)

	client.Get("/files?all=true").
		AssertOK().
		AssertJSONPath("total", 3)

	client.Get("/files?all=true&q="+url.QueryEscape("REPORT")).
		AssertOK().
		AssertJSONPath("total", 1).
		AssertJSONPath("data.0.id", rootFile.ID)

	client.Get("/files?all=true&mime=image").
		AssertOK().
		AssertJSONPath("total", 1).
		AssertJSONPath("data.0.id", childImage.ID)

	client.Get("/files?all=true&q=contract&mime=application").
		AssertOK().
		AssertJSONPath("total", 1).
		AssertJSONPath("data.0.id", childDoc.ID)

	client.Get("/files?all=true&mime=text").
		AssertOK().
		AssertJSONPath("total", 0)
}

func TestFileListingIsPaginated(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client = client.ActingAs(&user)

	for range 25 {
		client.Create(factories.File.For("user", user))
	}

	client.Get("/files").
		AssertOK().
		AssertJSONPath("current_page", 1).
		AssertJSONPath("per_page", 20).
		AssertJSONPath("total", 25).
		AssertJSONCount("data", 20)

	client.Get("/files?page=2").
		AssertOK().
		AssertJSONPath("current_page", 2).
		AssertJSONCount("data", 5)
}
