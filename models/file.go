package models

import "time"

type File struct {
	ID           int64     `json:"id"`
	UserID       int64     `json:"user_id"`
	FolderID     *int64    `json:"folder_id"`
	OriginalName string    `json:"original_name"`
	StorageKey   string    `json:"storage_key"`
	MimeType     string    `json:"mime_type"`
	Size         int64     `json:"size"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`

	User   *User   `json:"user,omitzero" model:"belongs_to"`
	Folder *Folder `json:"folder,omitzero" model:"belongs_to"`
}
