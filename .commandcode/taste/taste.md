# Taste

- Prefers explicit config over clever indirection: rejects YAML anchors/merge keys (`x-…: &app` + `<<: *app`) in docker-compose, asking for each service to spell out its own keys even at the cost of duplication. Confidence: 0.6
- Database config via separate `DB_USER`/`DB_PASSWORD`/`DB_NAME` env vars, not a single `DATABASE_URL` — tooling and scripts shouldn't assume `DATABASE_URL` exists in his environment. Confidence: 0.55
- Keeps logic in the application rather than the database: when offered DB triggers to maintain `updated_at`, chose to have the app (`UPDATE … SET updated_at = now()`) own it. Confidence: 0.5
- Prefers no speculative scaffolding, in code layout or in the database: don't create folders/files for things that don't exist yet (e.g. `loadtest/`, `scripts/seed/`), and don't add schema objects (indexes, columns, migrations) that have no current consumer — he pushes back with "do we need it in our current scope? will I benefit now?" and accepts dropping them. Confidence: 0.8
