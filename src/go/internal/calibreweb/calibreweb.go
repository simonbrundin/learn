// Package calibreweb läser ett Calibre-Web-bibliotek över HTTP.
//
// Calibre-Web publicerar hela biblioteket som OPDS-kataloger. Klienten
// navigerar katalogen, listar e-puberna och hämtar dem till den lokala
// kunskapsbasen. Inloggning sker med basic auth mot samma konto som webben.
package calibreweb

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// DefaultURL är biblioteket som används när ingen annan adress är satt.
const DefaultURL = "https://books.simonbrundin.com"

// acquisitionType är OPDS-medietypen för en nedladdningsbar e-pub.
const acquisitionType = "application/epub+zip"

// Book är en bok som Calibre-Web erbjuder som e-pub.
type Book struct {
	// ID är bokens stabila identifierare i Calibre-Web.
	ID string
	// Title är bokens titel.
	Title string
	// Authors är bokens författare.
	Authors []string
	// Language är bokens språk.
	Language string
	// Description är bokens sammanfattning.
	Description string
	// DownloadURL är den fullständiga adressen till e-pub-filen.
	DownloadURL string
	// Size är filens storlek i byte, om katalogen uppger den.
	Size int64
	// Updated är när boken senast ändrades på servern.
	Updated time.Time
}

// Author ger författarna som en kommaseparerad sträng.
func (b Book) Author() string {
	return strings.Join(b.Authors, ", ")
}

// CacheName ger ett stabilt filnamn för bokens e-pub i den lokala cachen.
func (b Book) CacheName() string {
	sum := sha256.Sum256([]byte(b.ID + "\x00" + b.Title))
	return hex.EncodeToString(sum[:8]) + ".epub"
}

// Client pratar med ett Calibre-Web-bibliotek.
type Client struct {
	baseURL  string
	user     string
	password string
	http     *http.Client
}

// New skapar en klient mot baseURL med angivna inloggningsuppgifter.
func New(baseURL, user, password string) *Client {
	return &Client{
		baseURL:  strings.TrimRight(baseURL, "/"),
		user:     user,
		password: password,
		http:     &http.Client{Timeout: 60 * time.Second},
	}
}

// FromEnv skapar en klient från miljövariablerna LEARN_CALIBRE_WEB_URL,
// LEARN_CALIBRE_WEB_USER och LEARN_CALIBRE_WEB_PASSWORD. Saknas
// uppgifterna läses de från 1Password-posten "Calibre" via op-kommandot,
// så att knappen fungerar utan extra konfiguration på arbetsmaskinen.
func FromEnv() (*Client, error) {
	baseURL := strings.TrimSpace(os.Getenv("LEARN_CALIBRE_WEB_URL"))
	if baseURL == "" {
		baseURL = DefaultURL
	}
	user := strings.TrimSpace(os.Getenv("LEARN_CALIBRE_WEB_USER"))
	password := os.Getenv("LEARN_CALIBRE_WEB_PASSWORD")

	if user == "" || password == "" {
		opUser, opPassword, err := onePasswordCredentials()
		if err != nil {
			return nil, err
		}
		if user == "" {
			user = opUser
		}
		if password == "" {
			password = opPassword
		}
	}
	if user == "" || password == "" {
		return nil, errors.New("inloggning till Calibre-Web saknas: sätt LEARN_CALIBRE_WEB_USER och LEARN_CALIBRE_WEB_PASSWORD")
	}
	return New(baseURL, user, password), nil
}

// onePasswordCredentials läser Calibre-inloggningen från 1Password.
//
// Båda fälten hämtas i ett anrop: 1Password kan behöva en bekräftelse i
// skrivbordsappen och då är varje extra anrop en extra väntan.
func onePasswordCredentials() (string, string, error) {
	if _, err := exec.LookPath("op"); err != nil {
		return "", "", errors.New("inloggning till Calibre-Web saknas: sätt LEARN_CALIBRE_WEB_USER och LEARN_CALIBRE_WEB_PASSWORD")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	output, err := exec.CommandContext(ctx, "op", "item", "get", "Calibre", "--format", "json", "--reveal").CombinedOutput()
	if err != nil {
		message := strings.TrimSpace(string(output))
		if message == "" {
			return "", "", fmt.Errorf("kunde inte läsa Calibre-inloggningen från 1Password: %w", err)
		}
		return "", "", fmt.Errorf("kunde inte läsa Calibre-inloggningen från 1Password: %w: %s", err, message)
	}
	var item struct {
		Fields []struct {
			Label string `json:"label"`
			Value string `json:"value"`
		} `json:"fields"`
	}
	if err := json.Unmarshal(output, &item); err != nil {
		return "", "", fmt.Errorf("kunde inte tolka 1Password-posten Calibre: %w", err)
	}
	var user, password string
	for _, field := range item.Fields {
		switch strings.ToLower(field.Label) {
		case "username":
			user = strings.TrimSpace(field.Value)
		case "password":
			password = strings.TrimSpace(field.Value)
		}
	}
	return user, password, nil
}

// BaseURL ger bibliotekets adress.
func (c *Client) BaseURL() string { return c.baseURL }

// Books listar alla e-puber i biblioteket.
func (c *Client) Books(ctx context.Context) ([]Book, error) {
	letters, err := c.navigation(ctx, "/opds/books")
	if err != nil {
		return nil, err
	}
	// Faller tillbaka på startsidan om bokkatalogen inte delar upp sig i
	// bokstäver. Då ligger böckerna direkt i katalogen.
	if len(letters) == 0 {
		return c.booksIn(ctx, resolve(c.baseURL, "/opds/books"))
	}

	seen := map[string]bool{}
	var books []Book
	for _, letter := range letters {
		found, err := c.booksIn(ctx, letter)
		if err != nil {
			return nil, err
		}
		for _, book := range found {
			if seen[book.ID] {
				continue
			}
			seen[book.ID] = true
			books = append(books, book)
		}
	}
	sort.Slice(books, func(i, j int) bool {
		return strings.ToLower(books[i].Title) < strings.ToLower(books[j].Title)
	})
	return books, nil
}

// Download hämtar bokens e-pub till dest.
//
// Stora e-puber kan brytas mitt i överföringen av Calibre-Web eller
// proxyn framför. Hämtningen sparas därför i en .part-fil och fortsätter
// med en Range-begäran där den slutade, i stället för att börja om.
func (c *Client) Download(ctx context.Context, book Book, dest string) error {
	if book.DownloadURL == "" {
		return fmt.Errorf("%s saknar nedladdningslänk", book.Title)
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	tmp := dest + ".part"
	defer os.Remove(tmp)

	const attempts = 5
	var lastErr error
	for attempt := 0; attempt < attempts; attempt++ {
		if err := c.downloadPart(ctx, book.DownloadURL, tmp); err != nil {
			lastErr = err
			if ctx.Err() != nil {
				return ctx.Err()
			}
			time.Sleep(time.Duration(attempt+1) * time.Second)
			continue
		}
		return os.Rename(tmp, dest)
	}
	return lastErr
}

// downloadPart hämtar resten av en fil till tmp och fortsätter från
// filens nuvarande storlek.
func (c *Client) downloadPart(ctx context.Context, target, tmp string) error {
	var offset int64
	if info, err := os.Stat(tmp); err == nil {
		offset = info.Size()
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return err
	}
	request.SetBasicAuth(c.user, c.password)
	if offset > 0 {
		request.Header.Set("Range", fmt.Sprintf("bytes=%d-", offset))
	}
	response, err := c.http.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()

	switch response.StatusCode {
	case http.StatusPartialContent:
		// Fortsätt skriva där den avbrutna hämtningen slutade.
	case http.StatusOK:
		// Servern ignorerade Range; börja om från början.
		offset = 0
	case http.StatusRequestedRangeNotSatisfiable:
		// Filen är redan komplett.
		return nil
	default:
		return fmt.Errorf("%s svarade %s", target, response.Status)
	}

	file, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	if offset == 0 {
		if err := file.Truncate(0); err != nil {
			file.Close()
			return err
		}
	}
	written, copyErr := io.Copy(file, response.Body)
	closeErr := file.Close()
	if copyErr != nil {
		return copyErr
	}
	if closeErr != nil {
		return closeErr
	}
	if response.ContentLength >= 0 && written != response.ContentLength {
		return fmt.Errorf("hämtningen avbröts efter %d av %d byte", written, response.ContentLength)
	}
	return nil
}

// navigation returnerar länkar till underkataloger i en OPDS-katalog.
func (c *Client) navigation(ctx context.Context, path string) ([]string, error) {
	feed, err := c.feed(ctx, resolve(c.baseURL, path))
	if err != nil {
		return nil, err
	}
	var hrefs []string
	for _, entry := range feed.Entries {
		for _, link := range entry.Links {
			if link.Rel == "subsection" && link.Href != "" {
				hrefs = append(hrefs, resolve(c.baseURL, link.Href))
			}
		}
	}
	return hrefs, nil
}

// booksIn läser alla böcker i en OPDS-katalog, inklusive följande sidor.
func (c *Client) booksIn(ctx context.Context, feedURL string) ([]Book, error) {
	var books []Book
	visited := map[string]bool{}
	for feedURL != "" && !visited[feedURL] {
		visited[feedURL] = true
		feed, err := c.feed(ctx, feedURL)
		if err != nil {
			return nil, err
		}
		for _, entry := range feed.Entries {
			book, ok := c.toBook(entry)
			if ok {
				books = append(books, book)
			}
		}
		feedURL = ""
		for _, link := range feed.Links {
			if link.Rel == "next" && link.Href != "" {
				feedURL = resolve(c.baseURL, link.Href)
			}
		}
	}
	return books, nil
}

// toBook översätter en OPDS-post till en bok om den har en e-pub.
func (c *Client) toBook(entry atomEntry) (Book, bool) {
	var download string
	var size int64
	var updated time.Time
	for _, link := range entry.Links {
		if link.Rel == "http://opds-spec.org/acquisition" && link.Type == acquisitionType {
			download = resolve(c.baseURL, link.Href)
			size = link.Length
			if link.Mtime != "" {
				updated, _ = time.Parse(time.RFC3339, link.Mtime)
			}
			break
		}
	}
	if download == "" {
		return Book{}, false
	}
	var authors []string
	for _, author := range entry.Authors {
		if name := strings.TrimSpace(author.Name); name != "" {
			authors = append(authors, name)
		}
	}
	return Book{
		ID:          entry.ID,
		Title:       strings.TrimSpace(entry.Title),
		Authors:     authors,
		Language:    strings.TrimSpace(entry.Language),
		Description: strings.TrimSpace(entry.Summary),
		DownloadURL: download,
		Size:        size,
		Updated:     updated,
	}, true
}

// feed hämtar och tolkar en OPDS-katalog.
func (c *Client) feed(ctx context.Context, feedURL string) (*atomFeed, error) {
	response, err := c.get(ctx, feedURL)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()

	var feed atomFeed
	if err := xml.NewDecoder(response.Body).Decode(&feed); err != nil {
		return nil, fmt.Errorf("kunde inte tolka OPDS från %s: %w", feedURL, err)
	}
	return &feed, nil
}

// get gör en autentiserad GET och kontrollerar statuskoden.
func (c *Client) get(ctx context.Context, target string) (*http.Response, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, err
	}
	request.SetBasicAuth(c.user, c.password)
	response, err := c.http.Do(request)
	if err != nil {
		return nil, err
	}
	if response.StatusCode != http.StatusOK {
		response.Body.Close()
		return nil, fmt.Errorf("%s svarade %s", target, response.Status)
	}
	return response, nil
}

// resolve gör en relativ länk absolut mot bibliotekets adress.
func resolve(baseURL, href string) string {
	base, err := url.Parse(strings.TrimRight(baseURL, "/") + "/")
	if err != nil {
		return href
	}
	relative, err := url.Parse(href)
	if err != nil {
		return href
	}
	return base.ResolveReference(relative).String()
}

// atomFeed är den del av OPDS-formatet som klienten behöver.
type atomFeed struct {
	Entries []atomEntry `xml:"entry"`
	Links   []atomLink  `xml:"link"`
}

// atomEntry är en post i en OPDS-katalog.
type atomEntry struct {
	ID       string       `xml:"id"`
	Title    string       `xml:"title"`
	Authors  []atomAuthor `xml:"author"`
	Summary  string       `xml:"summary"`
	Language string       `xml:"language"`
	Links    []atomLink   `xml:"link"`
}

// atomAuthor är en författare i en OPDS-post.
type atomAuthor struct {
	Name string `xml:"name"`
}

// atomLink är en länk i en OPDS-katalog.
type atomLink struct {
	Rel    string `xml:"rel,attr"`
	Href   string `xml:"href,attr"`
	Type   string `xml:"type,attr"`
	Length int64  `xml:"length,attr"`
	Mtime  string `xml:"mtime,attr"`
}
