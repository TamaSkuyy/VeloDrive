package feature_test

import (
	"net/url"
	"strconv"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestSigningInIsRateLimitedAfterRepeatedFailures(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", url.Values{
		"name": {"Ada Lovelace"}, "email": {"ada@example.com"},
		"password": {"secret-password"}, "password_confirmation": {"secret-password"},
	}).AssertRedirect("/drive")
	client.Post("/logout", nil).AssertRedirect("/login")

	jsonClient := client.WithHeader("Accept", "application/json")
	for range 5 {
		jsonClient.PostJSON("/login", map[string]any{
			"email": "ada@example.com", "password": "wrong-password",
		}).AssertUnprocessable().AssertInvalid("email")
	}

	jsonClient.PostJSON("/login", map[string]any{
		"email": "ada@example.com", "password": "secret-password",
	}).AssertUnprocessable().
		AssertInvalidMessage("email", "Too many login attempts. Please try again later.")
}

func TestRememberMeIssuesALongLivedCookie(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", url.Values{
		"name": {"Ada Lovelace"}, "email": {"ada@example.com"},
		"password": {"secret-password"}, "password_confirmation": {"secret-password"},
	}).AssertRedirect("/drive")
	client.Post("/logout", nil).AssertRedirect("/login")

	client.Post("/login", url.Values{
		"email": {"ada@example.com"}, "password": {"secret-password"}, "remember": {"1"},
	}).AssertRedirect("/drive").AssertCookiePresent("remember_web")

	users, err := model.Query[models.User]().WhereEq("email", "ada@example.com").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(users) != 1 || users[0].RememberToken == nil || *users[0].RememberToken == "" {
		t.Fatalf("expected a persisted remember token after remembering the login, got %+v", users)
	}
}

func TestAuthenticatedUsersAreRedirectedAwayFromAuthPages(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/login").AssertRedirect("/drive")
	client.ActingAs(&user).Get("/register").AssertRedirect("/drive")
}

func TestGuestsCannotSearchUsers(t *testing.T) {
	client := tests.New(t).WithHeader("Accept", "application/json")

	client.Get("/users?q=ada").AssertUnauthorized()
}

func TestEditorsCanMoveSharedFilesOnlyIntoFoldersTheyCanEdit(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	editor := client.Create(factories.User)
	stranger := client.Create(factories.User)

	ownerClient := client.ActingAs(&owner)
	privateFolder := client.Create(factories.Folder.For("user", owner))
	editableFolder := client.Create(factories.Folder.For("user", owner))
	rootFile := client.Create(factories.File.For("user", owner))

	ownerClient.PostJSON("/shares", map[string]any{
		"resource_type": "folder", "resource_id": editableFolder.ID,
		"grantee_id": editor.ID, "role": models.ShareRoleEditor,
	}).AssertCreated()
	ownerClient.PostJSON("/shares", map[string]any{
		"resource_type": "file", "resource_id": rootFile.ID,
		"grantee_id": editor.ID, "role": models.ShareRoleEditor,
	}).AssertCreated()

	filePath := "/files/" + strconv.FormatInt(rootFile.ID, 10)
	editorClient := client.ActingAs(&editor).WithHeader("Accept", "application/json")

	editorClient.PatchJSON(filePath, map[string]any{"folder_id": privateFolder.ID}).AssertForbidden()
	editorClient.PatchJSON(filePath, map[string]any{"folder_id": nil}).AssertForbidden()
	editorClient.PatchJSON(filePath, map[string]any{"folder_id": editableFolder.ID}).
		AssertOK().
		AssertJSONPath("folder_id", editableFolder.ID)

	otherFolder := client.Create(factories.Folder.For("user", stranger))
	ownerClient.PatchJSON(filePath, map[string]any{"folder_id": otherFolder.ID}).AssertNotFound()
}

func TestEditorsCanMoveSharedFoldersOnlyIntoFoldersTheyCanEdit(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	editor := client.Create(factories.User)

	ownerClient := client.ActingAs(&owner)
	privateFolder := client.Create(factories.Folder.For("user", owner))
	editableFolder := client.Create(factories.Folder.For("user", owner))
	sharedFolder := client.Create(factories.Folder.For("user", owner))

	ownerClient.PostJSON("/shares", map[string]any{
		"resource_type": "folder", "resource_id": editableFolder.ID,
		"grantee_id": editor.ID, "role": models.ShareRoleEditor,
	}).AssertCreated()
	ownerClient.PostJSON("/shares", map[string]any{
		"resource_type": "folder", "resource_id": sharedFolder.ID,
		"grantee_id": editor.ID, "role": models.ShareRoleEditor,
	}).AssertCreated()

	folderPath := "/folders/" + strconv.FormatInt(sharedFolder.ID, 10)
	editorClient := client.ActingAs(&editor).WithHeader("Accept", "application/json")

	editorClient.PatchJSON(folderPath, map[string]any{"parent_id": privateFolder.ID}).AssertForbidden()
	editorClient.PatchJSON(folderPath, map[string]any{"parent_id": nil}).AssertForbidden()
	editorClient.PatchJSON(folderPath, map[string]any{"parent_id": editableFolder.ID}).
		AssertOK().
		AssertJSONPath("parent_id", editableFolder.ID)
}

func TestOnlyOwnersCanCreateShares(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	editor := client.Create(factories.User)
	viewer := client.Create(factories.User)
	file := client.Create(factories.File.For("user", owner))

	ownerClient := client.ActingAs(&owner)
	ownerClient.PostJSON("/shares", map[string]any{
		"resource_type": "file", "resource_id": file.ID,
		"grantee_id": editor.ID, "role": models.ShareRoleEditor,
	}).AssertCreated()
	ownerClient.PostJSON("/shares", map[string]any{
		"resource_type": "file", "resource_id": file.ID,
		"grantee_id": viewer.ID, "role": models.ShareRoleViewer,
	}).AssertCreated()

	for _, actor := range []*models.User{&editor, &viewer} {
		client.ActingAs(actor).WithHeader("Accept", "application/json").
			PostJSON("/shares", map[string]any{
				"resource_type": "file", "resource_id": file.ID, "grantee_id": viewer.ID,
			}).AssertNotFound()
	}
}

func TestSharedFolderPageShowsOnlyTheSharedSubtreeInBreadcrumbs(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	viewer := client.Create(factories.User)

	root := client.Create(factories.Folder.For("user", owner))
	shared := client.Create(factories.Folder.For("user", owner).State(factories.InParent(root)))
	file := client.Create(factories.File.For("user", owner).State(factories.InFolder(shared)))

	client.ActingAs(&owner).PostJSON("/shares", map[string]any{
		"resource_type": "folder", "resource_id": shared.ID, "grantee_id": viewer.ID,
	}).AssertCreated()

	client.ActingAs(&viewer).Get("/drive/"+strconv.FormatInt(shared.ID, 10)).
		AssertOK().
		AssertInertia("Drive/Index").
		AssertProp("folder.name", shared.Name).
		AssertProp("breadcrumbs.0.name", shared.Name).
		AssertPropMissing("breadcrumbs.1").
		AssertProp("files.data.0.original_name", file.OriginalName)

	client.ActingAs(&owner).Get("/drive/"+strconv.FormatInt(shared.ID, 10)).
		AssertOK().
		AssertInertia("Drive/Index").
		AssertProp("breadcrumbs.0.name", root.Name).
		AssertProp("breadcrumbs.1.name", shared.Name)
}

func TestExpiredFolderSharesStopGrantingAccess(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	owner := client.Create(factories.User)
	grantee := client.Create(factories.User)

	folder := client.Create(factories.Folder.For("user", owner))
	file := client.ActingAs(&owner).
		Upload("/files", url.Values{"folder_id": {strconv.FormatInt(folder.ID, 10)}}, webtest.FakeImage("file", "secret.png", 1, 1)).
		AssertCreated().
		JSON[models.File]()

	expiresAt := client.Now().Add(2 * time.Minute).Format(time.RFC3339)
	client.ActingAs(&owner).PostJSON("/shares", map[string]any{
		"resource_type": "folder", "resource_id": folder.ID,
		"grantee_id": grantee.ID, "expires_at": expiresAt,
	}).AssertCreated()

	granteeClient := client.ActingAs(&grantee)
	granteeClient.Get("/drive/" + strconv.FormatInt(folder.ID, 10)).AssertOK()
	granteeClient.Get("/files/" + strconv.FormatInt(file.ID, 10)).AssertOK()

	client.Travel(3 * time.Minute)

	granteeClient.Get("/drive/" + strconv.FormatInt(folder.ID, 10)).AssertNotFound()
	granteeClient.Get("/files/" + strconv.FormatInt(file.ID, 10)).AssertNotFound()
	granteeClient.Get("/shared").AssertOK().AssertJSONPath("total", 0)
}

func TestEditorsCanDeleteSharedFoldersButViewersCannot(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	editor := client.Create(factories.User)
	viewer := client.Create(factories.User)

	folder := client.Create(factories.Folder.For("user", owner))
	child := client.Create(factories.Folder.For("user", owner).State(factories.InParent(folder)))
	file := client.Create(factories.File.For("user", owner).State(factories.InFolder(child)))

	ownerClient := client.ActingAs(&owner)
	ownerClient.PostJSON("/shares", map[string]any{
		"resource_type": "folder", "resource_id": folder.ID,
		"grantee_id": editor.ID, "role": models.ShareRoleEditor,
	}).AssertCreated()
	ownerClient.PostJSON("/shares", map[string]any{
		"resource_type": "folder", "resource_id": folder.ID,
		"grantee_id": viewer.ID, "role": models.ShareRoleViewer,
	}).AssertCreated()

	folderPath := "/folders/" + strconv.FormatInt(folder.ID, 10)
	client.ActingAs(&viewer).WithHeader("Accept", "application/json").Delete(folderPath).AssertNotFound()
	client.AssertModelExists(&folder)

	client.ActingAs(&editor).Delete(folderPath).AssertNoContent()
	client.AssertModelMissing(&folder)
	client.AssertModelMissing(&child)
	client.AssertModelMissing(&file)
}

func TestUserSearchTreatsLikeWildcardsLiterally(t *testing.T) {
	client := tests.New(t)
	searcher := client.Create(factories.User)
	percent := client.Create(factories.User)
	plain := client.Create(factories.User)

	if err := model.Update(client.Context(), &percent, db.Values{"name": "50% off"}); err != nil {
		t.Fatal(err)
	}
	if err := model.Update(client.Context(), &plain, db.Values{"name": "Plain Name"}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&searcher).Get("/users?q="+url.QueryEscape("%")).
		AssertOK().
		AssertJSONPath("0.name", "50% off")
}
