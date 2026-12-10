package feature_test

import (
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestGuestsAreRedirectedFromAppPages(t *testing.T) {
	client := tests.New(t)

	for _, path := range []string{"/drive", "/recent", "/shared-with-me"} {
		client.Get(path).AssertRedirect("/login")
	}
}

func TestGuestsCanOpenTheAuthPages(t *testing.T) {
	client := tests.New(t)

	client.Get("/login").AssertOK().AssertInertia("Auth/Login")
	client.Get("/register").AssertOK().AssertInertia("Auth/Register")
}

func TestUsersCanRegisterSignOutAndSignIn(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", url.Values{
		"name": {"Ada Lovelace"}, "email": {"ada@example.com"}, "password": {"secret-password"}, "password_confirmation": {"secret-password"},
	}).AssertRedirect("/drive")

	client.Get("/drive").AssertOK().AssertInertia("Drive/Index")
	client.Post("/logout", nil).AssertRedirect("/login")

	client.Post("/login", url.Values{"email": {"ada@example.com"}, "password": {"secret-password"}}).
		AssertRedirect("/drive")
}

func TestSigningInWithWrongCredentialsFails(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", url.Values{
		"name": {"Ada Lovelace"}, "email": {"ada@example.com"}, "password": {"secret-password"}, "password_confirmation": {"secret-password"},
	}).AssertRedirect("/drive")
	client.Post("/logout", nil).AssertRedirect("/login")

	client.WithHeader("Accept", "application/json").
		PostJSON("/login", map[string]any{"email": "ada@example.com", "password": "wrong-password"}).
		AssertUnprocessable().
		AssertInvalid("email")
}

func TestRegistrationValidatesInput(t *testing.T) {
	client := tests.New(t)
	existing := client.Create(factories.User)

	client.WithHeader("Accept", "application/json").
		PostJSON("/register", map[string]any{"name": "Someone", "email": existing.Email, "password": "secret-password", "password_confirmation": "secret-password"}).
		AssertUnprocessable().
		AssertInvalid("email")

	client.WithHeader("Accept", "application/json").
		PostJSON("/register", map[string]any{"name": "Someone", "email": "short@example.com", "password": "short", "password_confirmation": "short"}).
		AssertUnprocessable().
		AssertInvalid("password")
}

func TestDrivePageListsFoldersAndFiles(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	folder := client.Create(factories.Folder.For("user", user))
	file := client.Create(factories.File.For("user", user))

	client.ActingAs(&user).Get("/drive").
		AssertOK().
		AssertInertia("Drive/Index").
		AssertProp("title", "My Drive").
		AssertProp("folders.data.0.name", folder.Name).
		AssertProp("files.data.0.original_name", file.OriginalName).
		AssertProp("auth.user.name", user.Name)
}

func TestDriveBreadcrumbsFollowTheFolderChain(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	parent := client.Create(factories.Folder.For("user", user))
	child := client.Create(factories.Folder.For("user", user).State(factories.InParent(parent)))

	client.ActingAs(&user).Get("/drive/"+strconv.FormatInt(child.ID, 10)).
		AssertOK().
		AssertInertia("Drive/Index").
		AssertProp("folder.name", child.Name).
		AssertProp("title", child.Name).
		AssertProp("breadcrumbs.0.name", parent.Name).
		AssertProp("breadcrumbs.1.name", child.Name)
}

func TestUsersCanRenameAndMoveTheirFiles(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	other := client.Create(factories.User)
	folder := client.Create(factories.Folder.For("user", user))
	file := client.Create(factories.File.For("user", user))

	userClient := client.ActingAs(&user)
	userClient.PatchJSON("/files/"+strconv.FormatInt(file.ID, 10), map[string]any{"original_name": "renamed.pdf"}).
		AssertOK().
		AssertJSONPath("original_name", "renamed.pdf")

	userClient.PatchJSON("/files/"+strconv.FormatInt(file.ID, 10), map[string]any{"folder_id": folder.ID}).
		AssertOK().
		AssertJSONPath("folder_id", folder.ID)

	client.ActingAs(&other).PatchJSON("/files/"+strconv.FormatInt(file.ID, 10), map[string]any{"original_name": "stolen.pdf"}).
		AssertNotFound()
}

func TestEditorsCanUpdateSharedFilesButViewersCannot(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	editor := client.Create(factories.User)
	viewer := client.Create(factories.User)
	file := client.Create(factories.File.For("user", owner))

	ownerClient := client.ActingAs(&owner)
	ownerClient.PostJSON("/shares", map[string]any{
		"resource_type": "file", "resource_id": file.ID, "grantee_id": editor.ID, "role": "editor",
	}).AssertCreated()
	ownerClient.PostJSON("/shares", map[string]any{
		"resource_type": "file", "resource_id": file.ID, "grantee_id": viewer.ID, "role": "viewer",
	}).AssertCreated()

	client.ActingAs(&editor).
		PatchJSON("/files/"+strconv.FormatInt(file.ID, 10), map[string]any{"original_name": "edited.pdf"}).
		AssertOK().
		AssertJSONPath("original_name", "edited.pdf")

	client.ActingAs(&viewer).
		PatchJSON("/files/"+strconv.FormatInt(file.ID, 10), map[string]any{"original_name": "viewer.pdf"}).
		AssertNotFound()
}

func TestUsersSearchFindsOtherPeople(t *testing.T) {
	client := tests.New(t)
	me := client.Create(factories.User)
	stranger := client.Create(factories.User)

	type person struct {
		ID    int64  `json:"id"`
		Name  string `json:"name"`
		Email string `json:"email"`
	}

	found := client.ActingAs(&me).Get("/users?q=" + url.QueryEscape(stranger.Email)).
		AssertOK().
		JSON[[]person]()
	if len(found) != 1 || found[0].ID != stranger.ID || found[0].Email != stranger.Email {
		t.Fatalf("expected the search to find the other user, got %+v", found)
	}

	if self := client.ActingAs(&me).Get("/users?q=" + url.QueryEscape(me.Email)).
		AssertOK().
		JSON[[]person](); len(self) != 0 {
		t.Fatalf("expected the search to exclude the current user, got %+v", self)
	}
}

func TestSharedPageListsReceivedShares(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	grantee := client.Create(factories.User)
	file := client.Create(factories.File.For("user", owner))
	client.Create(factories.Share.For("user", owner).State(factories.Grantee(grantee)).State(factories.OnFile(file)))

	client.ActingAs(&grantee).Get("/shared-with-me").
		AssertOK().
		AssertInertia("Shared/Index").
		AssertProp("shares.data.0.role", models.ShareRoleViewer).
		AssertProp("shares.data.0.user.name", owner.Name)
}

func TestRecentFilesCarryTheirFolder(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())

	user := client.Create(factories.User)
	folder := client.Create(factories.Folder.For("user", user))
	client.Create(factories.File.For("user", user).State(factories.InFolder(folder)))
	client.ActingAs(&user).Get("/recent").
		AssertOK().
		AssertInertia("Drive/Recent").
		AssertProp("files.data.0.folder.name", folder.Name)
}
