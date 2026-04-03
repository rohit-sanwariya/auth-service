package models

import "time"

type IDP struct {
	ID           string    `db:"id"`
	DirectoryID  string    `db:"directory_id"`
	ProviderName string    `db:"provider_name"`
	ProviderType string    `db:"provider_type"`
	IssuerURL    string    `db:"issuer_url"`
	ClientID     string    `db:"client_id"`
	CreatedAt    time.Time `db:"created_at"`
	UpdatedAt    time.Time `db:"updated_at"`
}