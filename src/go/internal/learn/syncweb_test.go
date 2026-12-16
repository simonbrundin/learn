package learn

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/simon/repo-template/internal/calibreweb"
	"github.com/simon/repo-template/internal/store"
	"github.com/simon/repo-template/internal/testutil"
)

// fakeSource är ett webbibliotek som serverar en lokal testfil.
type fakeSource struct {
	books []calibreweb.Book
	epub  []byte
}

func (s *fakeSource) Books(context.Context) ([]calibreweb.Book, error) {
	return s.books, nil
}

func (s *fakeSource) Download(_ context.Context, _ calibreweb.Book, dest string) error {
	return os.WriteFile(dest, s.epub, 0o644)
}

func newFakeSource(t *testing.T, titles ...string) *fakeSource {
	t.Helper()
	epubPath, err := testutil.BuildEpub(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(epubPath)
	if err != nil {
		t.Fatal(err)
	}
	books := make([]calibreweb.Book, 0, len(titles))
	for _, title := range titles {
		books = append(books, calibreweb.Book{
			ID:          title,
			Title:       title,
			Authors:     []string{"Test Author"},
			DownloadURL: "http://example.test/" + title,
			Updated:     time.Now().Add(-time.Hour),
		})
	}
	return &fakeSource{books: books, epub: data}
}

func TestSyncWebImportsAndSkipsByTitle(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "learn.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	// En bok finns redan i kunskapsbasen, importerad från Calibre på disk.
	existing, err := testutil.BuildEpub(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ImportBook(existing, st, 10); err != nil {
		t.Fatal(err)
	}

	source := newFakeSource(t, "Thinking About Thinking", "Annan titel")
	cache := t.TempDir()
	result, err := SyncCalibreWeb(context.Background(), source, st, SyncOptions{MaxConcepts: 10, CacheDir: cache})
	if err != nil {
		t.Fatalf("synk misslyckades: %v", err)
	}
	if result.Skipped != 1 {
		t.Errorf("väntade 1 hoppad bok (samma titel), fick %d", result.Skipped)
	}
	if len(result.Imported) != 1 {
		t.Fatalf("väntade 1 importerad bok, fick %d", len(result.Imported))
	}
	books, err := st.ListBooks()
	if err != nil {
		t.Fatal(err)
	}
	if len(books) != 2 {
		t.Fatalf("väntade 2 böcker, fick %d", len(books))
	}

	// Andra körningen ska hoppa över båda: en via titel, en via cachefilen.
	result, err = SyncCalibreWeb(context.Background(), source, st, SyncOptions{MaxConcepts: 10, CacheDir: cache})
	if err != nil {
		t.Fatalf("andra synken misslyckades: %v", err)
	}
	if len(result.Imported) != 0 {
		t.Errorf("väntade inga nya böcker, fick %d", len(result.Imported))
	}
	if result.Skipped != 2 {
		t.Errorf("väntade 2 hoppade böcker, fick %d", result.Skipped)
	}
	books, _ = st.ListBooks()
	if len(books) != 2 {
		t.Fatalf("väntade fortfarande 2 böcker, fick %d", len(books))
	}
}

func TestSyncWebReimportsChangedBook(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "learn.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	source := newFakeSource(t, "Uppdaterad bok")
	cache := t.TempDir()
	if _, err := SyncCalibreWeb(context.Background(), source, st, SyncOptions{MaxConcepts: 10, CacheDir: cache}); err != nil {
		t.Fatal(err)
	}

	source.books[0].Updated = time.Now().Add(time.Hour)
	result, err := SyncCalibreWeb(context.Background(), source, st, SyncOptions{MaxConcepts: 10, CacheDir: cache})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Updated) != 1 {
		t.Fatalf("väntade 1 uppdaterad bok, fick %d", len(result.Updated))
	}
}

func TestSyncWebDryRunWritesNothing(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "learn.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	source := newFakeSource(t, "Torrkörning")
	result, err := SyncCalibreWeb(context.Background(), source, st, SyncOptions{
		MaxConcepts: 10,
		CacheDir:    t.TempDir(),
		DryRun:      true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Imported) != 1 {
		t.Fatalf("väntade 1 bok att rapportera, fick %d", len(result.Imported))
	}
	books, _ := st.ListBooks()
	if len(books) != 0 {
		t.Fatalf("dry-run skrev %d böcker", len(books))
	}
}
