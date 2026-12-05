package rut

import (
	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// Columns adds the {prefix}_num and {prefix}_vd columns that store a [Rut]
// embedded as db:"{prefix},embed". It returns the number column, so you can
// chain an index on it.
func Columns(t *schema.Blueprint, prefix string) *db.Column {
	num := t.Integer(prefix + "_num").Unsigned()
	t.Char(prefix + "_vd").Length(1)

	return num
}

// NullableColumns adds the same columns as [Columns], both accepting NULL, for
// a [NullRut]. It returns the number column.
func NullableColumns(t *schema.Blueprint, prefix string) *db.Column {
	num := t.Integer(prefix + "_num").Unsigned().Nullable()
	t.Char(prefix + "_vd").Length(1).Nullable()

	return num
}
