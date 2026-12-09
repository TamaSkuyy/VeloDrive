package feature_test

import (
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestFolderHierarchyAndFileRelationships(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	user := client.Create(factories.User)
	root := client.Create(factories.Folder.For("user", user))
	child := client.Create(factories.Folder.State(factories.InParent(root)))
	rootFile := client.Create(factories.File.For("user", user))
	nestedFile := client.Create(factories.File.State(factories.InFolder(child)))

	loadedRoot, err := model.Query[models.Folder]().
		With("user", "children", "files").
		Find(ctx, root.ID)
	if err != nil {
		t.Fatal(err)
	}
	if loadedRoot.User == nil || loadedRoot.User.ID != user.ID {
		t.Fatalf("expected folder user %d, got %+v", user.ID, loadedRoot.User)
	}
	if len(loadedRoot.Children) != 1 || loadedRoot.Children[0].ID != child.ID {
		t.Fatalf("expected 1 child folder (%d), got %+v", child.ID, loadedRoot.Children)
	}

	loadedChild, err := model.Query[models.Folder]().
		With("parent", "files").
		Find(ctx, child.ID)
	if err != nil {
		t.Fatal(err)
	}
	if loadedChild.Parent == nil || loadedChild.Parent.ID != root.ID {
		t.Fatalf("expected parent folder %d, got %+v", root.ID, loadedChild.Parent)
	}
	if len(loadedChild.Files) != 1 || loadedChild.Files[0].ID != nestedFile.ID {
		t.Fatalf("expected 1 nested file (%d), got %+v", nestedFile.ID, loadedChild.Files)
	}

	loadedUser, err := model.Query[models.User]().
		With("folders", "files").
		Find(ctx, user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(loadedUser.Folders) != 2 {
		t.Fatalf("expected 2 folders for user, got %d", len(loadedUser.Folders))
	}
	if len(loadedUser.Files) != 2 {
		t.Fatalf("expected 2 files for user, got %d", len(loadedUser.Files))
	}

	loadedRootFile, err := model.Query[models.File]().
		With("folder").
		Find(ctx, rootFile.ID)
	if err != nil {
		t.Fatal(err)
	}
	if loadedRootFile.Folder != nil {
		t.Fatalf("expected root file folder to be nil, got %+v", loadedRootFile.Folder)
	}
}

func TestDeletingParentFolderCascadesToDescendantsAndFiles(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	user := client.Create(factories.User)
	root := client.Create(factories.Folder.For("user", user))
	child := client.Create(factories.Folder.State(factories.InParent(root)))
	nestedFile := client.Create(factories.File.State(factories.InFolder(child)))

	if err := model.Delete(ctx, &root); err != nil {
		t.Fatal(err)
	}

	client.AssertModelMissing(&root)
	client.AssertModelMissing(&child)
	client.AssertModelMissing(&nestedFile)
}

func TestFileStorageKeyMustBeUnique(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	user := client.Create(factories.User)
	first := client.Create(factories.File.For("user", user))

	duplicate := models.File{
		UserID:       user.ID,
		OriginalName: "duplicate.pdf",
		StorageKey:   first.StorageKey,
		MimeType:     "application/pdf",
		Size:         512,
	}

	if err := model.Create(ctx, &duplicate); err == nil {
		t.Fatal("expected unique storage_key violation, got nil")
	}
}
