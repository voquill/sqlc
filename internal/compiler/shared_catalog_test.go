package compiler

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/sqlc-dev/sqlc/internal/config"
	"github.com/sqlc-dev/sqlc/internal/opts"
	"github.com/sqlc-dev/sqlc/internal/sql/ast"
)

func parsedCompiler(t *testing.T, schemas ...string) *Compiler {
	t.Helper()
	c, err := NewCompiler(config.SQL{Engine: config.EnginePostgreSQL}, config.CombinedSettings{}, opts.Parser{})
	if err != nil {
		t.Fatal(err)
	}
	if err := c.ParseCatalog(schemas); err != nil {
		t.Fatal(err)
	}
	return c
}

func TestParseCatalogSharedPerSchemaList(t *testing.T) {
	dir := t.TempDir()
	base := filepath.Join(dir, "base.sql")
	extra := filepath.Join(dir, "extra.sql")
	if err := os.WriteFile(base, []byte("CREATE TABLE a (id int, old int);"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(extra, []byte("ALTER TABLE a DROP COLUMN old;"), 0o644); err != nil {
		t.Fatal(err)
	}

	first := parsedCompiler(t, base)
	second := parsedCompiler(t, base)
	other := parsedCompiler(t, base, extra)

	if first.Catalog() != second.Catalog() {
		t.Error("same schema list: want one shared catalog")
	}
	if first.Catalog() == other.Catalog() {
		t.Error("different schema lists: want separate catalogs")
	}
	for name, tc := range map[string]struct {
		c    *Compiler
		want int
	}{"base": {first, 2}, "base and extra": {other, 1}} {
		table, err := tc.c.Catalog().GetTable(&ast.TableName{Name: "a"})
		if err != nil {
			t.Fatal(err)
		}
		if got := len(table.Columns); got != tc.want {
			t.Errorf("%s: got %d columns, want %d", name, got, tc.want)
		}
	}
}
