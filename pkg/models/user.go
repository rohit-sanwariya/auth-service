package models

import "time"

type User struct {
	ID           string    `db:"id"`
	TenantID     string    `db:"tenant_id"`
	DirectoryID  string    `db:"directory_id"`
	IDPID        string    `db:"idp_id"`
	Email        string    `db:"email"`
	Username     string    `db:"username"`
	PasswordHash string    `db:"password_hash"`
	FirstName    string    `db:"first_name"`
	LastName     string    `db:"last_name"`
	IsActive     bool      `db:"is_active"`
	IsVerified   bool      `db:"is_verified"`
	CreatedAt    time.Time `db:"created_at"`
	UpdatedAt    time.Time `db:"updated_at"`
}