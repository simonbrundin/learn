package api

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/simon/repo-template/internal/calibreweb"
	"github.com/simon/repo-template/internal/learn"
	"github.com/simon/repo-template/internal/store"
	"github.com/simon/repo-template/internal/testutil"
)

// stubSource är ett webbibliotek med en enda e-pub för API-testet.
type stubSource struct {
	epub []byte
}

func (s *stubSource) Books(context.Context) ([]calibreweb.Book, error) {
	return []calibreweb.Book{{
		ID:          "stub-1",
		Title:       "Stubbok",
		DownloadURL: "http://example.test/stub.epub",
		Updated:     time.Now().Add(-time.Hour),
	}}, nil
}

func (s *stubSource) Download(_ context.Context, _ calibreweb.Book, dest string) error {
	return os.WriteFile(dest, s.epub, 0o644)
}

func TestSyncStartsJobAndReportsStatus(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo, err := store.Open(filepath.Join(t.TempDir(), "api.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer repo.Close()

	epubPath, err := testutil.BuildEpub(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(epubPath)
	if err != nil {
		t.Fatal(err)
	}

	handlers := New(repo)
	handlers.sync.opts.CacheDir = t.TempDir()
	handlers.sync.newSource = func() (learn.BookSource, error) {
		return &stubSource{epub: data}, nil
	}

	router := gin.New()
	handlers.Register(router)

	recorder, body := request(t, router, http.MethodPost, "/sync", "")
	if recorder.Code != http.StatusAccepted {
		t.Fatalf("oväntad status: %d", recorder.Code)
	}
	if body["running"] != true {
		t.Fatalf("synken startade inte: %v", body)
	}

	deadline := time.Now().Add(5 * time.Second)
	for {
		recorder, body = request(t, router, http.MethodGet, "/sync", "")
		if recorder.Code != http.StatusOK {
			t.Fatalf("oväntad status: %d", recorder.Code)
		}
		if body["running"] == false {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("synken blev inte klar i tid")
		}
		time.Sleep(20 * time.Millisecond)
	}
	imported, ok := body["imported"].([]any)
	if !ok || len(imported) != 1 {
		t.Fatalf("väntade 1 importerad bok, fick: %v", body["imported"])
	}
	if body["summary"] == "" {
		t.Fatalf("sammanfattning saknas: %v", body)
	}
	books, err := repo.ListBooks()
	if err != nil {
		t.Fatal(err)
	}
	if len(books) != 1 {
		t.Fatalf("väntade 1 bok i databasen, fick %d", len(books))
	}
}
