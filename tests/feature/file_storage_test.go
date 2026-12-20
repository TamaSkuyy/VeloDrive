package feature_test

import (
	"context"
	"mime"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/handlers/files"
	"app/models"
	"app/tests"
)

// storedFile reloads a file record so tests can inspect server-only columns
// such as the storage key, which API responses never expose.
func storedFile(t *testing.T, ctx context.Context, id int64) models.File {
	t.Helper()

	file, err := model.Find[models.File](ctx, id)
	if err != nil {
		t.Fatalf("reloading file %d: %v", id, err)
	}

	return file
}

func TestUsersCanUploadAndDownloadTheirFiles(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	user := client.Create(factories.User)
	client = client.ActingAs(&user)

	image := webtest.FakeImage("file", "trip.png", 2, 2)

	file := client.Upload("/files", nil, image).AssertCreated().JSON[models.File]()
	if file.ID == 0 || file.UserID != user.ID {
		t.Fatalf("expected a file owned by user %d, got %+v", user.ID, file)
	}
	if file.OriginalName != "trip.png" {
		t.Fatalf("expected original_name %q, got %q", "trip.png", file.OriginalName)
	}
	if file.MimeType != "image/png" || file.Size != int64(len(image.Content)) {
		t.Fatalf("expected image/png of %d bytes, got %q of %d bytes", len(image.Content), file.MimeType, file.Size)
	}
	if file.FolderID != nil {
		t.Fatalf("expected a root-level file, got folder_id %d", *file.FolderID)
	}
	stored := storedFile(t, client.Context(), file.ID)
	if len(stored.StorageKey) != 44 || !strings.HasSuffix(stored.StorageKey, ".png") {
		t.Fatalf("expected a random 40-character storage key with a detected extension, got %q", stored.StorageKey)
	}
	if strings.Contains(stored.StorageKey, "trip") {
		t.Fatalf("expected the storage key to avoid the original filename, got %q", stored.StorageKey)
	}

	client.AssertModelExists(&file)
	client.Disk("local").
		AssertExists("files/"+stored.StorageKey).
		AssertContents("files/"+stored.StorageKey, string(image.Content))

	res := client.Get("/files/" + strconv.FormatInt(file.ID, 10))
	res.AssertOK().
		AssertDownload("trip.png").
		AssertHeaderContains("Content-Type", "image/png")
	if res.Body != string(image.Content) {
		t.Fatalf("expected the downloaded body to match the upload of %d bytes, got %d bytes", len(image.Content), len(res.Body))
	}

	again := client.Upload("/files", nil, image).AssertCreated().JSON[models.File]()
	if storedAgain := storedFile(t, client.Context(), again.ID); storedAgain.StorageKey == stored.StorageKey {
		t.Fatalf("expected a unique storage key per upload, both uploads stored as %q", stored.StorageKey)
	}
}

func TestDownloadsKeepTheOriginalFilename(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	user := client.Create(factories.User)
	client = client.ActingAs(&user)

	pdf := webtest.File{
		Field:   "file",
		Name:    "Laporan Keuangan.pdf",
		Content: []byte("%PDF-1.4\n%%EOF\n"),
	}

	file := client.Upload("/files", nil, pdf).AssertCreated().JSON[models.File]()
	if file.OriginalName != "Laporan Keuangan.pdf" {
		t.Fatalf("expected original_name %q, got %q", "Laporan Keuangan.pdf", file.OriginalName)
	}

	client.Get("/files/"+strconv.FormatInt(file.ID, 10)).
		AssertOK().
		AssertDownload("Laporan Keuangan.pdf").
		AssertHeaderContains("Content-Type", "application/pdf")
}

func TestFileShowSupportsInlineRenderingForPreview(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	user := client.Create(factories.User)
	client = client.ActingAs(&user)

	pdf := webtest.File{
		Field:   "file",
		Name:    "Laporan Keuangan.pdf",
		Content: []byte("%PDF-1.4\n%%EOF\n"),
	}
	file := client.Upload("/files", nil, pdf).AssertCreated().JSON[models.File]()
	path := "/files/" + strconv.FormatInt(file.ID, 10)

	client.Get(path).
		AssertOK().
		AssertDownload("Laporan Keuangan.pdf").
		AssertHeaderContains("Content-Disposition", "attachment")

	inline := client.Get(path + "?inline=1")
	inline.AssertOK().AssertHeaderContains("Content-Type", "application/pdf")
	kind, params, err := mime.ParseMediaType(inline.Header.Get("Content-Disposition"))
	if err != nil || kind != "inline" {
		t.Fatalf("expected an inline Content-Disposition for preview, got %q (err %v)", inline.Header.Get("Content-Disposition"), err)
	}
	if params["filename"] != "Laporan Keuangan.pdf" {
		t.Fatalf("inline filename = %q, want the original filename", params["filename"])
	}
	if inline.Body != string(pdf.Content) {
		t.Fatalf("expected the inline body to match the upload, got %d bytes", len(inline.Body))
	}
}

func TestUploadsRejectDisallowedFileTypes(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	user := client.Create(factories.User)
	client = client.ActingAs(&user)

	html := webtest.File{
		Field:   "file",
		Name:    "page.html",
		Content: []byte("<!doctype html><script>alert(1)</script>"),
	}

	client.WithHeader("Accept", "application/json").
		Upload("/files", nil, html).
		AssertUnprocessable().
		AssertInvalid("file")
	client.AssertDatabaseCount("files", 0)
}

func TestUploadsRejectFilesOverTheSizeLimit(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	user := client.Create(factories.User)
	client = client.ActingAs(&user)

	oversized := webtest.FakeFile("file", "report.pdf", files.MaxUploadKB+1)

	client.WithHeader("Accept", "application/json").
		Upload("/files", nil, oversized).
		AssertUnprocessable().
		AssertInvalidMessage("file", "must not be greater than 51200 kilobytes")
	client.AssertDatabaseCount("files", 0)
}

func TestGuestsCannotUploadDownloadOrDeleteFiles(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk()).WithHeader("Accept", "application/json")

	client.Upload("/files", nil, webtest.FakeImage("file", "photo.png", 1, 1)).AssertUnauthorized()
	client.Get("/files/1").AssertUnauthorized()
	client.Get("/files/1?inline=1").AssertUnauthorized()
	client.Delete("/files/1").AssertUnauthorized()
}

func TestUsersCannotAccessAnotherUsersFiles(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	owner := client.Create(factories.User)
	intruder := client.Create(factories.User)
	file := client.Create(factories.File.For("user", owner))
	folder := client.Create(factories.Folder.For("user", owner))

	client = client.ActingAs(&intruder)

	client.Get("/files/" + strconv.FormatInt(file.ID, 10)).AssertNotFound()
	client.Delete("/files/" + strconv.FormatInt(file.ID, 10)).AssertNotFound()
	client.Upload("/files", url.Values{"folder_id": {strconv.FormatInt(folder.ID, 10)}}, webtest.FakeImage("file", "photo.png", 1, 1)).AssertNotFound()

	client.AssertModelExists(&file)
	client.AssertDatabaseCount("files", 1)
}

func TestDeletingAFileRemovesItsRecordAndStoredObject(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	user := client.Create(factories.User)
	client = client.ActingAs(&user)

	file := client.Upload("/files", nil, webtest.FakeImage("file", "receipt.png", 1, 1)).AssertCreated().JSON[models.File]()
	stored := storedFile(t, client.Context(), file.ID)

	client.Delete("/files/" + strconv.FormatInt(file.ID, 10)).AssertNoContent()

	client.AssertModelMissing(&file)
	client.Disk("local").AssertMissing("files/" + stored.StorageKey)
}

func TestUploadsCanTargetAFolderTheUserOwns(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	user := client.Create(factories.User)
	folder := client.Create(factories.Folder.For("user", user))
	client = client.ActingAs(&user)

	file := client.Upload("/files",
		url.Values{"folder_id": {strconv.FormatInt(folder.ID, 10)}},
		webtest.FakeImage("file", "nested.png", 1, 1),
	).AssertCreated().JSON[models.File]()

	if file.FolderID == nil || *file.FolderID != folder.ID {
		t.Fatalf("expected folder_id %d, got %+v", folder.ID, file.FolderID)
	}
}

func TestUploadsTruncateOriginalNamesToTheColumnWidth(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	user := client.Create(factories.User)
	client = client.ActingAs(&user)

	name := strings.Repeat("a", 300) + ".txt"
	content := []byte("notes")

	file := client.Upload("/files", nil, webtest.File{Field: "file", Name: name, Content: content}).
		AssertCreated().
		JSON[models.File]()

	if got := utf8.RuneCountInString(file.OriginalName); got != 255 {
		t.Fatalf("expected original_name truncated to 255 characters, got %d", got)
	}
	client.Disk("local").AssertContents("files/"+storedFile(t, client.Context(), file.ID).StorageKey, string(content))
}
