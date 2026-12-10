package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_09_151950_create_folders_table", Run: createFoldersTable},
	{Name: "2026_12_09_151958_create_files_table", Run: createFilesTable},
	{Name: "2026_12_10_160000_create_shares_table", Run: createSharesTable},
}
