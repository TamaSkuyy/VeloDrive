package models

import (
	"testing"
	"time"
)

func TestShareIsExpired(t *testing.T) {
	now := time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC)
	past := now.Add(-time.Second)
	future := now.Add(time.Second)

	cases := []struct {
		name      string
		expiresAt *time.Time
		want      bool
	}{
		{name: "no expiry", expiresAt: nil, want: false},
		{name: "future", expiresAt: &future, want: false},
		{name: "exactly now", expiresAt: &now, want: true},
		{name: "past", expiresAt: &past, want: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := (Share{ExpiresAt: tc.expiresAt}).IsExpired(now); got != tc.want {
				t.Fatalf("IsExpired = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestStrongestRole(t *testing.T) {
	now := time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC)
	past := now.Add(-time.Hour)
	future := now.Add(time.Hour)

	cases := []struct {
		name   string
		shares []Share
		want   string
	}{
		{name: "none", shares: nil, want: ""},
		{name: "viewer only", shares: []Share{{Role: ShareRoleViewer}}, want: ShareRoleViewer},
		{name: "editor only", shares: []Share{{Role: ShareRoleEditor}}, want: ShareRoleEditor},
		{
			name:   "editor wins over viewer",
			shares: []Share{{Role: ShareRoleViewer}, {Role: ShareRoleEditor}},
			want:   ShareRoleEditor,
		},
		{
			name:   "editor wins regardless of order",
			shares: []Share{{Role: ShareRoleEditor}, {Role: ShareRoleViewer}},
			want:   ShareRoleEditor,
		},
		{
			name:   "expired editor is ignored",
			shares: []Share{{Role: ShareRoleEditor, ExpiresAt: &past}, {Role: ShareRoleViewer, ExpiresAt: &future}},
			want:   ShareRoleViewer,
		},
		{
			name:   "all expired",
			shares: []Share{{Role: ShareRoleEditor, ExpiresAt: &past}, {Role: ShareRoleViewer, ExpiresAt: &past}},
			want:   "",
		},
		{
			name:   "unknown role is ignored",
			shares: []Share{{Role: "owner"}},
			want:   "",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := strongestRole(tc.shares, now); got != tc.want {
				t.Fatalf("strongestRole = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestRoleAllows(t *testing.T) {
	cases := []struct {
		role     string
		required string
		want     bool
	}{
		{role: ShareRoleViewer, required: ShareRoleViewer, want: true},
		{role: ShareRoleViewer, required: ShareRoleEditor, want: false},
		{role: ShareRoleEditor, required: ShareRoleViewer, want: true},
		{role: ShareRoleEditor, required: ShareRoleEditor, want: true},
		{role: "", required: ShareRoleViewer, want: false},
		{role: "", required: ShareRoleEditor, want: false},
	}

	for _, tc := range cases {
		if got := roleAllows(tc.role, tc.required); got != tc.want {
			t.Errorf("roleAllows(%q, %q) = %v, want %v", tc.role, tc.required, got, tc.want)
		}
	}
}
