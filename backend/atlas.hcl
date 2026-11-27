# GORM models are the source of truth; Atlas diffs them into versioned SQL.
#   make migrate-diff name=add_rooms   -> writes migrations/<ts>_add_rooms.sql
#   make migrate                       -> applies pending migrations to DB_URL

data "external_schema" "gorm" {
  program = ["go", "run", "-mod=mod", "./cmd/atlasloader"]
}

env "gorm" {
  src = data.external_schema.gorm.url
  # Throwaway Postgres used by Atlas to compute diffs (needs Docker running).
  dev = "docker://postgres/17/dev?search_path=public"
  url = getenv("DB_URL")

  migration {
    dir = "file://migrations"
  }

  format {
    migrate {
      diff = "{{ sql . \"  \" }}"
    }
  }
}
