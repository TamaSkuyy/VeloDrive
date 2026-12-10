package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Share = factory.New(func(_ *factory.Faker) models.Share {
	return models.Share{
		Role: models.ShareRoleViewer,
	}
}).For("user", User)

// Grantee points the share at a user instead of a public token.
func Grantee(user models.User) func(*factory.Faker, *models.Share) {
	return func(_ *factory.Faker, share *models.Share) {
		share.GranteeID = &user.ID
	}
}

// OnFile points the share at a file and makes the file's owner the grantor.
func OnFile(file models.File) func(*factory.Faker, *models.Share) {
	return func(_ *factory.Faker, share *models.Share) {
		share.UserID = file.UserID
		share.FileID = &file.ID
	}
}

// OnFolder points the share at a folder and makes the folder's owner the
// grantor.
func OnFolder(folder models.Folder) func(*factory.Faker, *models.Share) {
	return func(_ *factory.Faker, share *models.Share) {
		share.UserID = folder.UserID
		share.FolderID = &folder.ID
	}
}

// WithToken points the share at an anonymous link instead of a user.
func WithToken(token string) func(*factory.Faker, *models.Share) {
	return func(_ *factory.Faker, share *models.Share) {
		share.Token = &token
	}
}
