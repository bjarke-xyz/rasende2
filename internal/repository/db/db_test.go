package db

import (
	"fmt"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/pressly/goose/v3"
)

type testConnectionString string

func (s testConnectionString) ConnectionString() string { return string(s) }

func TestOpenWriterSerializesConcurrentWrites(t *testing.T) {
	connString := testConnectionString("file:" + filepath.Join(t.TempDir(), "test.db"))
	database, err := OpenWriter(connString)
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()

	if got := database.Stats().MaxOpenConnections; got != 1 {
		t.Fatalf("writer max open connections = %d, want 1", got)
	}
	readDB, err := Open(connString)
	if err != nil {
		t.Fatal(err)
	}
	defer readDB.Close()
	if readDB == database {
		t.Fatal("read and write pools should be separate")
	}
	if got := readDB.Stats().MaxOpenConnections; got != 0 {
		t.Fatalf("read pool max open connections = %d, want unlimited (0)", got)
	}
	firstRead, err := readDB.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer firstRead.Rollback()
	secondRead, err := readDB.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer secondRead.Rollback()
	if got := readDB.Stats().OpenConnections; got < 2 {
		t.Fatalf("read pool open connections = %d, want at least 2 concurrent connections", got)
	}
	if _, err := database.Exec("CREATE TABLE writes (value INTEGER)"); err != nil {
		t.Fatal(err)
	}

	const writes = 32
	var wg sync.WaitGroup
	errs := make(chan error, writes)
	for i := 0; i < writes; i++ {
		wg.Add(1)
		go func(value int) {
			defer wg.Done()
			_, err := database.Exec("INSERT INTO writes (value) VALUES (?)", value)
			if err != nil {
				errs <- fmt.Errorf("insert %d: %w", value, err)
			}
		}(i)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}

	var count int
	if err := database.QueryRow("SELECT COUNT(*) FROM writes").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != writes {
		t.Fatalf("inserted %d rows, want %d", count, writes)
	}
}

func TestTimestampMigrationStoresUnixSeconds(t *testing.T) {
	connString := testConnectionString("file:" + filepath.Join(t.TempDir(), "timestamps.db") + "?_pragma=foreign_keys(1)")
	database, err := OpenWriter(connString)
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()

	if err := Migrate("up", database); err != nil {
		t.Fatalf("initial migration: %v", err)
	}
	if err := goose.DownTo(database, "migrations", 19); err != nil {
		t.Fatalf("roll back timestamp migration: %v", err)
	}

	_, err = database.Exec(`
		INSERT INTO rss_items (item_id, site_name, title, published, inserted_at)
		VALUES ('test-item', 'test-site', 'title', '2024-03-01 10:00:00+00:00', '2024-03-01 10:00:01+00:00');
		INSERT INTO fake_news (site_name, title, content, published)
		VALUES ('test-site', 'fake-title', 'content', '2024-03-01 10:00:00+00:00');
		INSERT INTO site_count (site_id, article_count, updated_at)
		VALUES (1, 1, '2024-03-01 10:00:00+00:00');
		INSERT INTO users (email, created_at, updated_at)
		VALUES ('test@example.com', '2024-03-01 10:00:00', '2024-03-01 10:00:01');
		INSERT INTO magic_links (user_id, otp_hash, link_code, expires_at, created_at, updated_at)
		VALUES (1, 'hash', 'code', '2024-03-02 10:00:00', '2024-03-01 10:00:00', '2024-03-01 10:00:01');`)
	if err != nil {
		t.Fatalf("seed legacy timestamps: %v", err)
	}

	if err := Migrate("up", database); err != nil {
		t.Fatalf("timestamp migration: %v", err)
	}

	want := time.Date(2024, 3, 1, 10, 0, 0, 0, time.UTC).Unix()
	for _, tt := range []struct {
		name  string
		query string
		want  int64
	}{
		{"rss published", "SELECT typeof(published), published FROM rss_items WHERE item_id = 'test-item'", want},
		{"rss inserted_at", "SELECT typeof(inserted_at), inserted_at FROM rss_items WHERE item_id = 'test-item'", want + 1},
		{"fake news published", "SELECT typeof(published), published FROM fake_news WHERE title = 'fake-title'", want},
		{"site count updated_at", "SELECT typeof(updated_at), updated_at FROM site_count WHERE site_id = 1", want},
		{"user created_at", "SELECT typeof(created_at), created_at FROM users WHERE email = 'test@example.com'", want},
		{"user updated_at", "SELECT typeof(updated_at), updated_at FROM users WHERE email = 'test@example.com'", want + 1},
		{"magic link created_at", "SELECT typeof(created_at), created_at FROM magic_links WHERE link_code = 'code'", want},
		{"magic link updated_at", "SELECT typeof(updated_at), updated_at FROM magic_links WHERE link_code = 'code'", want + 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var storageType string
			var timestamp int64
			if err := database.QueryRow(tt.query).Scan(&storageType, &timestamp); err != nil {
				t.Fatal(err)
			}
			if storageType != "integer" || timestamp != tt.want {
				t.Errorf("stored value = %s/%d, want integer/%d", storageType, timestamp, tt.want)
			}
		})
	}

	var expiresType string
	var expiresAt int64
	if err := database.QueryRow("SELECT typeof(expires_at), expires_at FROM magic_links WHERE link_code = 'code'").Scan(&expiresType, &expiresAt); err != nil {
		t.Fatal(err)
	}
	if wantExpires := time.Date(2024, 3, 2, 10, 0, 0, 0, time.UTC).Unix(); expiresType != "integer" || expiresAt != wantExpires {
		t.Errorf("expires_at = %s/%d, want integer/%d", expiresType, expiresAt, wantExpires)
	}

	if _, err := database.Exec("INSERT INTO users (email) VALUES ('default@example.com')"); err != nil {
		t.Fatalf("insert user with timestamp defaults: %v", err)
	}
	var createdType string
	if err := database.QueryRow("SELECT typeof(created_at) FROM users WHERE email = 'default@example.com'").Scan(&createdType); err != nil {
		t.Fatal(err)
	}
	if createdType != "integer" {
		t.Errorf("default created_at type = %q, want integer", createdType)
	}

	var integrity string
	if err := database.QueryRow("PRAGMA integrity_check").Scan(&integrity); err != nil {
		t.Fatal(err)
	}
	if integrity != "ok" {
		t.Errorf("integrity_check = %q, want ok", integrity)
	}
}
