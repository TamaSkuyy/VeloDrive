package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var File = factory.New(func(fake *factory.Faker) models.File {
	return models.File{
		OriginalName: fake.Slug() + ".pdf",
		StorageKey:   fake.UUID(),
		MimeType:     fake.Pick("application/pdf", "image/png", "text/plain"),
		Size:         int64(fake.Number(128, 1_048_576)),
	}
}).For("user", User)

func InFolder(folder models.Folder) func(*factory.Faker, *models.File) {
	return func(_ *factory.Faker, file *models.File) {
		file.UserID = folder.UserID
		file.FolderID = &folder.ID
	}
}
