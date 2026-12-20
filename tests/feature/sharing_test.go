package feature_test

import (
	"net/url"
	"strconv"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func filePath(id int64) string {
	return "/files/" + strconv.FormatInt(id, 10)
}

func TestOwnersCanShareFilesWithOtherUsers(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	owner := client.Create(factories.User)
	grantee := client.Create(factories.User)
	stranger := client.Create(factories.User)

	image := webtest.FakeImage("file", "blueprint.png", 1, 1)
	file := client.ActingAs(&owner).
		Upload("/files", nil, image).
		AssertCreated().
		JSON[models.File]()

	share := client.ActingAs(&owner).
		PostJSON("/shares", map[string]any{
			"resource_type": "file",
			"resource_id":   file.ID,
			"grantee_id":    grantee.ID,
		}).
		AssertCreated().
		JSON[models.Share]()
	if share.ID == 0 || share.UserID != owner.ID {
		t.Fatalf("expected a share from user %d, got %+v", owner.ID, share)
	}
	if share.GranteeID == nil || *share.GranteeID != grantee.ID {
		t.Fatalf("expected grantee %d, got %+v", grantee.ID, share.GranteeID)
	}
	if share.FileID == nil || *share.FileID != file.ID || share.FolderID != nil {
		t.Fatalf("expected a file share on file %d, got %+v", file.ID, share)
	}
	if share.Role != models.ShareRoleViewer || share.Token != nil {
		t.Fatalf("expected a viewer user share without a token, got %+v", share)
	}

	granteeClient := client.ActingAs(&grantee)
	granteeClient.Get(filePath(file.ID)).
		AssertOK().
		AssertDownload("blueprint.png")
	granteeClient.Delete(filePath(file.ID)).AssertNotFound()

	granteeClient.Get("/shared").
		AssertOK().
		AssertJSONPath("total", 1).
		AssertJSONPath("data.0.id", share.ID).
		AssertJSONPath("data.0.file_id", file.ID).
		AssertJSONPath("data.0.role", models.ShareRoleViewer).
		AssertJSONPath("data.0.user.name", owner.Name)

	granteeClient.Delete("/shares/" + strconv.FormatInt(share.ID, 10)).AssertNotFound()
	client.AssertModelExists(&share)

	strangerClient := client.ActingAs(&stranger)
	strangerClient.Get(filePath(file.ID)).AssertNotFound()
	strangerClient.Get("/shared").AssertOK().AssertJSONPath("total", 0)
	strangerClient.PostJSON("/shares", map[string]any{
		"resource_type": "file",
		"resource_id":   file.ID,
		"grantee_id":    stranger.ID,
	}).AssertNotFound()
}

func TestEditorsCanDeleteSharedFilesAndViewersCannot(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	owner := client.Create(factories.User)
	editor := client.Create(factories.User)
	viewer := client.Create(factories.User)

	ownerClient := client.ActingAs(&owner)
	deletable := ownerClient.Upload("/files", nil, webtest.FakeImage("file", "draft.png", 1, 1)).
		AssertCreated().
		JSON[models.File]()
	readonly := ownerClient.Upload("/files", nil, webtest.FakeImage("file", "final.png", 1, 1)).
		AssertCreated().
		JSON[models.File]()
	deletableKey := storedFile(t, client.Context(), deletable.ID).StorageKey
	readonlyKey := storedFile(t, client.Context(), readonly.ID).StorageKey

	ownerClient.PostJSON("/shares", map[string]any{
		"resource_type": "file",
		"resource_id":   deletable.ID,
		"grantee_id":    editor.ID,
		"role":          models.ShareRoleEditor,
	}).AssertCreated()
	ownerClient.PostJSON("/shares", map[string]any{
		"resource_type": "file",
		"resource_id":   readonly.ID,
		"grantee_id":    viewer.ID,
	}).AssertCreated()

	client.ActingAs(&editor).Delete(filePath(deletable.ID)).AssertNoContent()
	client.AssertModelMissing(&deletable)
	client.Disk("local").AssertMissing("files/" + deletableKey)

	client.ActingAs(&viewer).Delete(filePath(readonly.ID)).AssertNotFound()
	client.AssertModelExists(&readonly)
	client.Disk("local").AssertExists("files/" + readonlyKey)
}

func TestFolderSharesGrantAccessToTheirContents(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	owner := client.Create(factories.User)
	grantee := client.Create(factories.User)

	root := client.Create(factories.Folder.For("user", owner))
	child := client.Create(factories.Folder.State(factories.InParent(root)))
	file := client.ActingAs(&owner).
		Upload("/files", url.Values{"folder_id": {strconv.FormatInt(child.ID, 10)}}, webtest.FakeImage("file", "nested.png", 1, 1)).
		AssertCreated().
		JSON[models.File]()

	client.ActingAs(&owner).PostJSON("/shares", map[string]any{
		"resource_type": "folder",
		"resource_id":   root.ID,
		"grantee_id":    grantee.ID,
	}).AssertCreated()

	granteeClient := client.ActingAs(&grantee)
	granteeClient.Get("/folders/" + strconv.FormatInt(root.ID, 10)).AssertOK()
	granteeClient.Get("/folders?parent_id="+strconv.FormatInt(root.ID, 10)).
		AssertOK().
		AssertJSONPath("total", 1).
		AssertJSONPath("data.0.id", child.ID)
	granteeClient.Get("/files?folder_id="+strconv.FormatInt(child.ID, 10)).
		AssertOK().
		AssertJSONPath("total", 1).
		AssertJSONPath("data.0.id", file.ID)
	granteeClient.Get(filePath(file.ID)).
		AssertOK().
		AssertDownload("nested.png")
}

func TestEditorsCanRenameSharedFoldersAndViewersCannot(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	owner := client.Create(factories.User)
	editor := client.Create(factories.User)
	viewer := client.Create(factories.User)

	editable := client.Create(factories.Folder.For("user", owner))
	readonly := client.Create(factories.Folder.For("user", owner))

	ownerClient := client.ActingAs(&owner)
	ownerClient.PostJSON("/shares", map[string]any{
		"resource_type": "folder",
		"resource_id":   editable.ID,
		"grantee_id":    editor.ID,
		"role":          models.ShareRoleEditor,
	}).AssertCreated()
	ownerClient.PostJSON("/shares", map[string]any{
		"resource_type": "folder",
		"resource_id":   readonly.ID,
		"grantee_id":    viewer.ID,
	}).AssertCreated()

	renamed := client.ActingAs(&editor).
		PatchJSON("/folders/"+strconv.FormatInt(editable.ID, 10), map[string]any{"name": "Reviewed"}).
		AssertOK().
		JSON[models.Folder]()
	if renamed.Name != "Reviewed" {
		t.Fatalf("expected folder name %q, got %q", "Reviewed", renamed.Name)
	}

	stored, err := model.Find[models.Folder](ctx, editable.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Name != "Reviewed" {
		t.Fatalf("expected the stored folder to be renamed, got %q", stored.Name)
	}

	client.ActingAs(&viewer).
		PatchJSON("/folders/"+strconv.FormatInt(readonly.ID, 10), map[string]any{"name": "Hijacked"}).
		AssertNotFound()
	client.ActingAs(&viewer).Delete("/folders/" + strconv.FormatInt(readonly.ID, 10)).AssertNotFound()
	client.AssertModelExists(&readonly)
}

func TestLinkSharesAllowAnonymousDownloads(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	owner := client.Create(factories.User)

	image := webtest.FakeImage("file", "cover.png", 1, 1)
	file := client.ActingAs(&owner).
		Upload("/files", nil, image).
		AssertCreated().
		JSON[models.File]()

	share := client.ActingAs(&owner).
		PostJSON("/shares", map[string]any{
			"resource_type": "file",
			"resource_id":   file.ID,
		}).
		AssertCreated().
		JSON[models.Share]()
	if share.Token == nil || *share.Token == "" {
		t.Fatalf("expected a tokenized link share, got %+v", share)
	}
	token := *share.Token

	client.Get("/shared/"+token).
		AssertOK().
		AssertInertia("Public/Share").
		AssertProp("expired", false).
		AssertProp("file.original_name", "cover.png")
	download := client.Get("/shared/" + token + "/download")
	download.AssertOK().AssertDownload("cover.png")
	if download.Body != string(image.Content) {
		t.Fatalf("expected the shared download to match the upload, got %d bytes", len(download.Body))
	}

	client.Get("/shared/not-a-real-token").AssertOK().AssertInertia("Public/Share").AssertProp("expired", true)
	client.Get("/shared/not-a-real-token/download").AssertNotFound()

	client.ActingAs(&owner).Delete("/shares/" + strconv.FormatInt(share.ID, 10)).AssertNoContent()
	client.AssertModelMissing(&share)
	client.Get("/shared/"+token).AssertOK().AssertInertia("Public/Share").AssertProp("expired", true)
	client.Get("/shared/" + token + "/download").AssertNotFound()
}

func TestExpiredSharesStopGrantingAccess(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	owner := client.Create(factories.User)
	grantee := client.Create(factories.User)

	file := client.ActingAs(&owner).
		Upload("/files", nil, webtest.FakeImage("file", "old.png", 1, 1)).
		AssertCreated().
		JSON[models.File]()

	expiresAt := client.Now().Add(2 * time.Minute).Format(time.RFC3339)
	ownerClient := client.ActingAs(&owner)
	ownerClient.PostJSON("/shares", map[string]any{
		"resource_type": "file",
		"resource_id":   file.ID,
		"grantee_id":    grantee.ID,
		"expires_at":    expiresAt,
	}).AssertCreated()
	link := ownerClient.PostJSON("/shares", map[string]any{
		"resource_type": "file",
		"resource_id":   file.ID,
		"expires_at":    expiresAt,
	}).AssertCreated().JSON[models.Share]()
	if link.Token == nil {
		t.Fatalf("expected a tokenized link share, got %+v", link)
	}

	client.Travel(3 * time.Minute)

	granteeClient := client.ActingAs(&grantee)
	granteeClient.Get(filePath(file.ID)).AssertNotFound()
	granteeClient.Get("/shared").AssertOK().AssertJSONPath("total", 0)
	client.Get("/shared/"+*link.Token).AssertOK().AssertInertia("Public/Share").AssertProp("expired", true)
	client.Get("/shared/" + *link.Token + "/download").AssertNotFound()

	// An expired share no longer blocks granting the same target again.
	renewed := client.Now().Add(10 * time.Minute).Format(time.RFC3339)
	ownerClient.PostJSON("/shares", map[string]any{
		"resource_type": "file",
		"resource_id":   file.ID,
		"grantee_id":    grantee.ID,
		"expires_at":    renewed,
	}).AssertCreated()
	granteeClient.Get(filePath(file.ID)).AssertOK().AssertDownload("old.png")
}

func TestShareExpiryFollowsTheApplicationClock(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	owner := client.Create(factories.User)
	grantee := client.Create(factories.User)

	file := client.ActingAs(&owner).
		Upload("/files", nil, webtest.FakeImage("file", "brief.png", 1, 1)).
		AssertCreated().
		JSON[models.File]()

	expiresAt := client.Now().Add(5 * time.Minute).Format(time.RFC3339)
	ownerClient := client.ActingAs(&owner)
	ownerClient.PostJSON("/shares", map[string]any{
		"resource_type": "file",
		"resource_id":   file.ID,
		"grantee_id":    grantee.ID,
		"expires_at":    expiresAt,
	}).AssertCreated()
	link := ownerClient.PostJSON("/shares", map[string]any{
		"resource_type": "file",
		"resource_id":   file.ID,
		"expires_at":    expiresAt,
	}).AssertCreated().JSON[models.Share]()
	if link.Token == nil {
		t.Fatalf("expected a tokenized link share, got %+v", link)
	}

	granteeClient := client.ActingAs(&grantee)
	granteeClient.Get(filePath(file.ID)).AssertOK().AssertDownload("brief.png")
	granteeClient.Get("/shared").AssertOK().AssertJSONPath("total", 1)
	granteeClient.Get("/drive").AssertOK().AssertInertia("Drive/Index").AssertProp("sharedCount", 1)
	client.Get("/shared/"+*link.Token).AssertOK().AssertInertia("Public/Share").AssertProp("expired", false)
	client.Get("/shared/" + *link.Token + "/download").AssertOK().AssertDownload("brief.png")

	client.Travel(10 * time.Minute)

	granteeClient.Get(filePath(file.ID)).AssertNotFound()
	granteeClient.Get("/shared").AssertOK().AssertJSONPath("total", 0)
	granteeClient.Get("/drive").AssertOK().AssertInertia("Drive/Index").AssertProp("sharedCount", 0)
	client.Get("/shared/"+*link.Token).AssertOK().AssertInertia("Public/Share").AssertProp("expired", true)
	client.Get("/shared/" + *link.Token + "/download").AssertNotFound()
}

func TestShareCreationValidatesInputAndTargets(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	grantee := client.Create(factories.User)
	stranger := client.Create(factories.User)
	file := client.Create(factories.File.For("user", owner))
	folder := client.Create(factories.Folder.For("user", owner))

	ownerClient := client.ActingAs(&owner)
	ownerClient.WithHeader("Accept", "application/json").
		PostJSON("/shares", map[string]any{"resource_id": file.ID, "grantee_id": grantee.ID}).
		AssertUnprocessable().
		AssertInvalid("resource_type")
	ownerClient.WithHeader("Accept", "application/json").
		PostJSON("/shares", map[string]any{"resource_type": "drive", "resource_id": file.ID}).
		AssertUnprocessable().
		AssertInvalid("resource_type")
	ownerClient.WithHeader("Accept", "application/json").
		PostJSON("/shares", map[string]any{"resource_type": "file"}).
		AssertUnprocessable().
		AssertInvalid("resource_id")
	ownerClient.WithHeader("Accept", "application/json").
		PostJSON("/shares", map[string]any{"resource_type": "folder", "resource_id": folder.ID}).
		AssertUnprocessable().
		AssertInvalid("resource_type")
	ownerClient.WithHeader("Accept", "application/json").
		PostJSON("/shares", map[string]any{
			"resource_type": "file",
			"resource_id":   file.ID,
			"grantee_id":    grantee.ID + 999_999,
		}).AssertUnprocessable().AssertInvalid("grantee_id")
	ownerClient.WithHeader("Accept", "application/json").
		PostJSON("/shares", map[string]any{
			"resource_type": "file",
			"resource_id":   file.ID,
			"grantee_id":    owner.ID,
		}).AssertUnprocessable().AssertInvalid("grantee_id")

	ownerClient.WithHeader("Accept", "application/json").
		PostJSON("/shares", map[string]any{
			"resource_type": "file",
			"resource_id":   file.ID,
			"grantee_id":    grantee.ID,
			"expires_at":    "2020-01-01T00:00:00Z",
		}).AssertUnprocessable().AssertInvalid("expires_at")
	ownerClient.WithHeader("Accept", "application/json").
		PostJSON("/shares", map[string]any{
			"resource_type": "file",
			"resource_id":   file.ID,
			"role":          "editor",
		}).AssertUnprocessable().AssertInvalid("role")
	ownerClient.WithHeader("Accept", "application/json").
		PostJSON("/shares", map[string]any{
			"resource_type": "file",
			"resource_id":   file.ID,
			"grantee_id":    grantee.ID,
			"role":          "owner",
		}).AssertUnprocessable().AssertInvalid("role")

	ownerClient.PostJSON("/shares", map[string]any{
		"resource_type": "file",
		"resource_id":   file.ID,
		"grantee_id":    grantee.ID,
	}).AssertCreated()
	ownerClient.WithHeader("Accept", "application/json").
		PostJSON("/shares", map[string]any{
			"resource_type": "file",
			"resource_id":   file.ID,
			"grantee_id":    grantee.ID,
		}).AssertUnprocessable().AssertInvalid("grantee_id")

	client.ActingAs(&stranger).WithHeader("Accept", "application/json").
		PostJSON("/shares", map[string]any{
			"resource_type": "file",
			"resource_id":   file.ID,
			"grantee_id":    stranger.ID,
		}).AssertNotFound()
}

func TestSharedDownloadRoutesAreRateLimited(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	owner := client.Create(factories.User)
	file := client.ActingAs(&owner).
		Upload("/files", nil, webtest.FakeImage("file", "wallpaper.png", 1, 1)).
		AssertCreated().
		JSON[models.File]()
	share := client.ActingAs(&owner).
		PostJSON("/shares", map[string]any{
			"resource_type": "file",
			"resource_id":   file.ID,
		}).
		AssertCreated().
		JSON[models.Share]()

	download := "/shared/" + *share.Token + "/download"
	for range 30 {
		client.Get(download).AssertOK()
	}
	client.Get(download).AssertTooManyRequests()

	client.Get("/shared/" + *share.Token).AssertOK()
}

func TestGuestsCannotManageShares(t *testing.T) {
	client := tests.New(t).WithHeader("Accept", "application/json")

	client.PostJSON("/shares", map[string]any{}).AssertUnauthorized()
	client.Get("/shared").AssertUnauthorized()
	client.Delete("/shares/1").AssertUnauthorized()
}
