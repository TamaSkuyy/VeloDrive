package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Folder = factory.New(func(fake *factory.Faker) models.Folder {
	return models.Folder{
		Name: fake.Word(),
	}
}).For("user", User)

func InParent(parent models.Folder) func(*factory.Faker, *models.Folder) {
	return func(_ *factory.Faker, folder *models.Folder) {
		folder.UserID = parent.UserID
		folder.ParentID = &parent.ID
	}
}
