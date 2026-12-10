package feature_test

import (
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

type folderDetail struct {
	Folder      models.Folder `json:"folder"`
	Breadcrumbs []struct {
		ID   int64  `json:"id"`
		Name string `json:"name"`
	} `json:"breadcrumbs"`
}

func TestUsersCanCreateNestedFolders(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client = client.ActingAs(&user)

	root := client.PostJSON("/folders", map[string]any{"name": "Documents"}).
		AssertCreated().
		JSON[models.Folder]()
	if root.ID == 0 || root.UserID != user.ID || root.Name != "Documents" || root.ParentID != nil {
		t.Fatalf("expected a root folder named Documents for user %d, got %+v", user.ID, root)
	}

	child := client.PostJSON("/folders", map[string]any{"name": "Reports", "parent_id": root.ID}).
		AssertCreated().
		JSON[models.Folder]()
	if child.ParentID == nil || *child.ParentID != root.ID {
		t.Fatalf("expected %q under folder %d, got %+v", "Reports", root.ID, child)
	}
}

func TestFolderCreationValidatesInputAndOwnership(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	other := client.Create(factories.User)
	otherFolder := client.Create(factories.Folder.For("user", other))
	client = client.ActingAs(&user)

	client.WithHeader("Accept", "application/json").
		PostJSON("/folders", map[string]any{"name": ""}).
		AssertUnprocessable().
		AssertInvalid("name")

	client.WithHeader("Accept", "application/json").
		PostJSON("/folders", map[string]any{"name": "Elsewhere", "parent_id": otherFolder.ID}).
		AssertNotFound()

	client.AssertDatabaseCount("folders", 1)
}

func TestUsersCanRenameAndMoveFolders(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	user := client.Create(factories.User)
	client = client.ActingAs(&user)

	root := client.Create(factories.Folder.For("user", user))
	child := client.Create(factories.Folder.State(factories.InParent(root)))
	grandchild := client.Create(factories.Folder.State(factories.InParent(child)))

	renamed := client.PatchJSON("/folders/"+strconv.FormatInt(root.ID, 10), map[string]any{"name": "Archive"}).
		AssertOK().
		JSON[models.Folder]()
	if renamed.Name != "Archive" {
		t.Fatalf("expected folder name %q, got %q", "Archive", renamed.Name)
	}

	moved := client.PatchJSON("/folders/"+strconv.FormatInt(grandchild.ID, 10), map[string]any{"parent_id": root.ID}).
		AssertOK().
		JSON[models.Folder]()
	if moved.ParentID == nil || *moved.ParentID != root.ID {
		t.Fatalf("expected folder %d under %d, got %+v", grandchild.ID, root.ID, moved)
	}

	toRoot := client.PatchJSON("/folders/"+strconv.FormatInt(child.ID, 10), map[string]any{"parent_id": nil}).
		AssertOK().
		JSON[models.Folder]()
	if toRoot.ParentID != nil {
		t.Fatalf("expected folder %d at the drive root, got parent %d", child.ID, *toRoot.ParentID)
	}

	stored, err := model.Find[models.Folder](ctx, child.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.ParentID != nil {
		t.Fatalf("expected the stored folder at the root, got parent %d", *stored.ParentID)
	}
}

func TestFoldersCannotMoveInsideThemselves(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	user := client.Create(factories.User)
	client = client.ActingAs(&user)

	root := client.Create(factories.Folder.For("user", user))
	child := client.Create(factories.Folder.State(factories.InParent(root)))

	client.WithHeader("Accept", "application/json").
		PatchJSON("/folders/"+strconv.FormatInt(child.ID, 10), map[string]any{"parent_id": child.ID}).
		AssertUnprocessable().
		AssertInvalid("parent_id")

	client.WithHeader("Accept", "application/json").
		PatchJSON("/folders/"+strconv.FormatInt(root.ID, 10), map[string]any{"parent_id": child.ID}).
		AssertUnprocessable().
		AssertInvalid("parent_id")

	stored, err := model.Find[models.Folder](ctx, root.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.ParentID != nil {
		t.Fatalf("expected the rejected move to leave folder %d at the root, got parent %d", root.ID, *stored.ParentID)
	}
}

func TestFolderShowReturnsBreadcrumbs(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	other := client.Create(factories.User)
	client = client.ActingAs(&user)

	root := client.Create(factories.Folder.For("user", user))
	child := client.Create(factories.Folder.State(factories.InParent(root)))
	grandchild := client.Create(factories.Folder.State(factories.InParent(child)))
	otherFolder := client.Create(factories.Folder.For("user", other))

	detail := client.Get("/folders/" + strconv.FormatInt(grandchild.ID, 10)).
		AssertOK().
		JSON[folderDetail]()
	if detail.Folder.ID != grandchild.ID {
		t.Fatalf("expected folder %d, got %+v", grandchild.ID, detail.Folder)
	}

	want := []int64{root.ID, child.ID, grandchild.ID}
	if len(detail.Breadcrumbs) != len(want) {
		t.Fatalf("expected %d breadcrumbs, got %+v", len(want), detail.Breadcrumbs)
	}
	for i, id := range want {
		if detail.Breadcrumbs[i].ID != id {
			t.Fatalf("expected breadcrumb %d to be folder %d, got %+v", i, id, detail.Breadcrumbs)
		}
	}

	client.Get("/folders/" + strconv.FormatInt(otherFolder.ID, 10)).AssertNotFound()
}

func TestDeletingAFolderRemovesItsContents(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	user := client.Create(factories.User)
	client = client.ActingAs(&user)

	root := client.Create(factories.Folder.For("user", user))
	child := client.Create(factories.Folder.State(factories.InParent(root)))
	grandchild := client.Create(factories.Folder.State(factories.InParent(child)))
	sibling := client.Create(factories.Folder.For("user", user))

	rootFile := client.Upload("/files", url.Values{"folder_id": {strconv.FormatInt(root.ID, 10)}},
		webtest.FakeImage("file", "cover.png", 1, 1)).AssertCreated().JSON[models.File]()
	nestedFile := client.Upload("/files", url.Values{"folder_id": {strconv.FormatInt(grandchild.ID, 10)}},
		webtest.File{Field: "file", Name: "report.pdf", Content: []byte("%PDF-1.4\n%%EOF\n")}).AssertCreated().JSON[models.File]()

	client.Delete("/folders/" + strconv.FormatInt(root.ID, 10)).AssertNoContent()

	for _, folder := range []models.Folder{root, child, grandchild} {
		client.AssertModelMissing(&folder)
	}
	client.AssertModelExists(&sibling)
	for _, file := range []models.File{rootFile, nestedFile} {
		client.AssertModelMissing(&file)
		client.Disk("local").AssertMissing("files/" + file.StorageKey)
	}
	client.AssertDatabaseCount("files", 0)
}

func TestFolderListingIsPaginatedAndFiltered(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	user := client.Create(factories.User)
	other := client.Create(factories.User)
	client = client.ActingAs(&user)

	for range 24 {
		client.Create(factories.Folder.For("user", user))
	}
	budget := client.Create(factories.Folder.For("user", user))
	if err := model.Update(ctx, &budget, db.Values{"name": "Budget 2026"}); err != nil {
		t.Fatal(err)
	}
	client.Create(factories.Folder.For("user", other))

	first := client.Get("/folders").AssertOK()
	first.AssertJSONPath("current_page", 1).
		AssertJSONPath("per_page", 20).
		AssertJSONPath("total", 25).
		AssertJSONCount("data", 20)

	client.Get("/folders?page=2").
		AssertOK().
		AssertJSONPath("current_page", 2).
		AssertJSONCount("data", 5)

	client.Get("/folders?q="+url.QueryEscape("budget 2026")).
		AssertOK().
		AssertJSONPath("total", 1).
		AssertJSONPath("data.0.id", budget.ID)

	nested := client.Create(factories.Folder.State(factories.InParent(budget)))
	client.Get("/folders?parent_id="+strconv.FormatInt(budget.ID, 10)).
		AssertOK().
		AssertJSONPath("total", 1).
		AssertJSONPath("data.0.id", nested.ID)

	client.Get("/folders?all=true").
		AssertOK().
		AssertJSONPath("total", 26)
}

func TestGuestsCannotManageFolders(t *testing.T) {
	client := tests.New(t).WithHeader("Accept", "application/json")

	client.PostJSON("/folders", map[string]any{"name": "Documents"}).AssertUnauthorized()
	client.Get("/folders").AssertUnauthorized()
	client.Get("/folders/1").AssertUnauthorized()
	client.PatchJSON("/folders/1", map[string]any{"name": "Archive"}).AssertUnauthorized()
	client.Delete("/folders/1").AssertUnauthorized()
	client.Get("/files").AssertUnauthorized()
}
