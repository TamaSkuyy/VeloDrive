package models

import "time"

type Folder struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	ParentID  *int64    `json:"parent_id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	User     *User    `json:"user,omitzero" model:"belongs_to"`
	Parent   *Folder  `json:"parent,omitzero" model:"belongs_to,foreign_key=parent_id"`
	Children []Folder `json:"children,omitzero" model:"has_many,foreign_key=parent_id"`
	Files    []File   `json:"files,omitzero" model:"has_many"`
}
