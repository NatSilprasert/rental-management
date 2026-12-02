// Command atlasloader prints the SQL schema of all GORM models so Atlas can
// diff it against the migrations directory (see atlas.hcl).
// Add every new GORM model (from a module's adapter/postgres) to the list below.
package main

import (
	"fmt"
	"io"
	"os"

	"ariga.io/atlas-provider-gorm/gormschema"

	authpg "rental-management/backend/internal/modules/auth/adapter/postgres"
	chatbotpg "rental-management/backend/internal/modules/chatbot/adapter/postgres"
	onboardingpg "rental-management/backend/internal/modules/onboarding/adapter/postgres"
	roompg "rental-management/backend/internal/modules/room/adapter/postgres"
	userpg "rental-management/backend/internal/modules/user/adapter/postgres"
	workspacepg "rental-management/backend/internal/modules/workspace/adapter/postgres"
)

func main() {
	models := []any{
		&userpg.User{},
		&authpg.Session{},
		&workspacepg.Workspace{},
		&workspacepg.Member{},
		&workspacepg.Invitation{},
		&onboardingpg.Referral{},
		&roompg.Room{},
		&roompg.Photo{},
		&chatbotpg.Intent{},
		&chatbotpg.Settings{},
	}

	stmts, err := gormschema.New("postgres").Load(models...)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load gorm schema: %v\n", err)
		os.Exit(1)
	}
	_, _ = io.WriteString(os.Stdout, stmts)
}
