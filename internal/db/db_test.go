package db_test

import (
	"database/sql"
	"os"
	"path/filepath"
	"slices"
	"testing"

	_ "github.com/mattn/go-sqlite3"

	"codeberg.org/nullndvoid/mail/internal/db"
)

const SeedPath = "seed/dev.sql"

func openSeededDB(t *testing.T) *sql.DB {
	t.Helper()

	path := filepath.Join(t.TempDir(), "test.db")
	dsn := "file:" + path + "?_foreign_keys=on&_journal_mode=DELETE&_busy_timeout=5000"
	conn, err := sql.Open("sqlite3", dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })

	if err := db.InitSchema(conn); err != nil {
		t.Fatal(err)
	}

	seed, err := os.ReadFile(SeedPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(string(seed)); err != nil {
		t.Fatal(err)
	}

	return conn
}

// Tests various views starting with mail_* to ensure I don't introduce regressions.
func TestMailViews(t *testing.T) {
	t.Parallel()

	conn := openSeededDB(t)

	cases := []struct {
		name  string
		query string
		args  []any
		want  []string
	}{
		{
			name:  "enabled domains only",
			query: "SELECT name FROM mail_domains ORDER BY name",
			want:  []string{"example.test"},
		},
		{
			name:  "disabled domain lookup",
			query: "SELECT 1 FROM mail_domains WHERE name = ?",
			args:  []any{"disabled.test"},
			want:  nil,
		},
		{
			name:  "visible mailboxes",
			query: "SELECT address FROM mail_mailboxes ORDER BY address",
			want: []string{
				"admin@example.test",
				"auth@example.test",
				"friend@example.test",
				"noreply@example.test",
			},
		},
		{
			name:  "mailbox password",
			query: "SELECT password FROM mail_mailboxes WHERE address = ?",
			args:  []any{"admin@example.test"},
			want:  []string{"{PLAIN}password"},
		},
		{
			name:  "mailbox quota",
			query: "SELECT quota_bytes FROM mail_mailboxes WHERE address = ?",
			args:  []any{"friend@example.test"},
			want:  []string{"1073741824"},
		},
		{
			name:  "mailbox without password hidden",
			query: "SELECT address FROM mail_mailboxes WHERE address = ?",
			args:  []any{"newbie@example.test"},
			want:  nil,
		},
		{
			name:  "mailbox of disabled owner hidden",
			query: "SELECT address FROM mail_mailboxes WHERE address = ?",
			args:  []any{"rm-me@example.test"},
			want:  nil,
		},
		{
			name:  "disabled mailbox hidden",
			query: "SELECT address FROM mail_mailboxes WHERE address = ?",
			args:  []any{"off@example.test"},
			want:  nil,
		},
		{
			name:  "mailbox on disabled domain hidden",
			query: "SELECT address FROM mail_mailboxes WHERE address = ?",
			args:  []any{"ghost@disabled.test"},
			want:  nil,
		},
		{
			name:  "visible aliases",
			query: "SELECT address || ' -> ' || destination FROM mail_aliases ORDER BY address, destination",
			want: []string{
				"@example.test -> admin@example.test",
				"postmaster@example.test -> admin@example.test",
				"shop@example.test -> friend@elsewhere.test",
				"shop@example.test -> friend@example.test",
			},
		},
		{
			name:  "wildcard alias lookup",
			query: "SELECT destination FROM mail_aliases WHERE address = ?",
			args:  []any{"@example.test"},
			want:  []string{"admin@example.test"},
		},
		{
			name:  "alias with multiple destinations",
			query: "SELECT destination FROM mail_aliases WHERE address = ? ORDER BY destination",
			args:  []any{"shop@example.test"},
			want:  []string{"friend@elsewhere.test", "friend@example.test"},
		},
		{
			name:  "alias of disabled owner hidden",
			query: "SELECT destination FROM mail_aliases WHERE address = ?",
			args:  []any{"gone-alias@example.test"},
			want:  nil,
		},
		{
			name:  "disabled alias hidden",
			query: "SELECT destination FROM mail_aliases WHERE address = ?",
			args:  []any{"paused@example.test"},
			want:  nil,
		},
		{
			name:  "alias on disabled domain hidden",
			query: "SELECT destination FROM mail_aliases WHERE address = ?",
			args:  []any{"abuse@disabled.test"},
			want:  nil,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			rows, err := conn.Query(tc.query, tc.args...)
			if err != nil {
				t.Fatal(err)
			}
			defer rows.Close()

			var got []string
			for rows.Next() {
				var s string
				if err := rows.Scan(&s); err != nil {
					t.Fatal(err)
				}
				got = append(got, s)
			}
			if err := rows.Err(); err != nil {
				t.Fatal(err)
			}

			if !slices.Equal(got, tc.want) {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}
