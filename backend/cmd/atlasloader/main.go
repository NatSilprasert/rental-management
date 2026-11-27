// Command atlasloader prints the SQL schema of all GORM models so Atlas can
// diff it against the migrations directory (see atlas.hcl).
// Add every new model to the list below.
package main

import (
	"fmt"
	"io"
	"os"

	"ariga.io/atlas-provider-gorm/gormschema"
)

func main() {
	models := []any{
		// &user.User{}, &workspace.Workspace{}, &room.Room{}, ...
	}

	stmts, err := gormschema.New("postgres").Load(models...)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load gorm schema: %v\n", err)
		os.Exit(1)
	}
	_, _ = io.WriteString(os.Stdout, stmts)
}
