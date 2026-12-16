package calibreweb

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

const booksFeed = `<?xml version="1.0" encoding="UTF-8"?>
<feed xmlns="http://www.w3.org/2005/Atom">
  <title>Calibre-Web</title>
  <entry>
    <title>A</title>
    <link rel="subsection" href="/opds/books/letter/A" type="application/atom+xml"/>
  </entry>
  <entry>
    <title>B</title>
    <link rel="subsection" href="/opds/books/letter/B" type="application/atom+xml"/>
  </entry>
</feed>`

const letterFeed = `<?xml version="1.0" encoding="UTF-8"?>
<feed xmlns="http://www.w3.org/2005/Atom" xmlns:dcterms="http://purl.org/dc/terms/">
  <title>Calibre-Web</title>
  <entry>
    <title>Första boken</title>
    <id>urn:uuid:book-1</id>
    <author><name>Anna Andersson</name></author>
    <dcterms:language>swe</dcterms:language>
    <summary>En bok om tänkande.</summary>
    <link rel="http://opds-spec.org/acquisition" href="/opds/download/1/epub/"
          length="1234" mtime="2026-12-09T12:00:00+00:00" type="application/epub+zip"/>
  </entry>
  %s
</feed>`

func TestBooksListsEpubs(t *testing.T) {
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, password, ok := r.BasicAuth()
		if !ok || user != "admin" || password != "secret" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		switch r.URL.Path {
		case "/opds/books":
			fmt.Fprint(w, booksFeed)
		case "/opds/books/letter/A":
			fmt.Fprintf(w, letterFeed, "")
		case "/opds/books/letter/B":
			// En katalog utan e-pub ska inte ge någon bok.
			fmt.Fprint(w, `<?xml version="1.0"?><feed xmlns="http://www.w3.org/2005/Atom"></feed>`)
		case "/opds/download/1/epub/":
			fmt.Fprint(w, "epub-innehåll")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client := New(server.URL, "admin", "secret")
	books, err := client.Books(context.Background())
	if err != nil {
		t.Fatalf("kunde inte lista böcker: %v", err)
	}
	if len(books) != 1 {
		t.Fatalf("väntade 1 bok, fick %d", len(books))
	}
	book := books[0]
	if book.Title != "Första boken" {
		t.Errorf("fel titel: %q", book.Title)
	}
	if book.Author() != "Anna Andersson" {
		t.Errorf("fel författare: %q", book.Author())
	}
	if book.Language != "swe" {
		t.Errorf("fel språk: %q", book.Language)
	}
	if book.DownloadURL != server.URL+"/opds/download/1/epub/" {
		t.Errorf("fel nedladdningslänk: %q", book.DownloadURL)
	}

	dest := filepath.Join(t.TempDir(), "bok.epub")
	if err := client.Download(context.Background(), book, dest); err != nil {
		t.Fatalf("kunde inte hämta boken: %v", err)
	}
	data, err := os.ReadFile(dest)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "epub-innehåll" {
		t.Errorf("fel innehåll: %q", data)
	}
}

func TestBooksRejectsBadCredentials(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer server.Close()

	client := New(server.URL, "admin", "fel")
	if _, err := client.Books(context.Background()); err == nil {
		t.Fatal("väntade ett fel vid fel inloggning")
	}
}
