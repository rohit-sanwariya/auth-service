

package models

import "time"

type Tenant struct {
	ID string 	`db:"id"`
	Name string `db:"name"`
	Slug string `db:"slug"`
	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
}
