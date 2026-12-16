package learn

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/simon/repo-template/internal/calibreweb"
	"github.com/simon/repo-template/internal/model"
	"github.com/simon/repo-template/internal/store"
)

// BookSource är ett bibliotek som kan lista och hämta e-puber.
type BookSource interface {
	// Books listar bibliotekets böcker.
	Books(ctx context.Context) ([]calibreweb.Book, error)
	// Download hämtar bokens e-pub till dest.
	Download(ctx context.Context, book calibreweb.Book, dest string) error
}

// retryFailedAfter är hur länge en misslyckad hämtning väntar innan den
// prövas igen.
const retryFailedAfter = 15 * time.Minute

// DefaultCacheDir ger platsen där hämtade e-puber sparas.
// Miljövariabeln LEARN_BOOK_CACHE har företräde.
func DefaultCacheDir() string {
	if override := os.Getenv("LEARN_BOOK_CACHE"); override != "" {
		return override
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return filepath.Join("calibre-web")
	}
	return filepath.Join(home, ".learn", "calibre-web")
}

// SyncCalibreWeb hämtar de e-puber från ett Calibre-Web-bibliotek som
// saknas i kunskapsbasen. Böcker som redan importerats hoppas över,
// oavsett om de kom från Calibre på disk eller från webben. En bok som
// ändrats på servern importeras om, och en misslyckad import prövas inte
// igen förrän boken ändrats.
func SyncCalibreWeb(ctx context.Context, source BookSource, repo store.Repository, opts SyncOptions) (*SyncResult, error) {
	books, err := source.Books(ctx)
	if err != nil {
		return nil, err
	}

	existing, err := repo.ListBooks()
	if err != nil {
		return nil, err
	}
	byPath := map[string]model.Book{}
	byTitle := map[string]model.Book{}
	for _, book := range existing {
		byPath[filepath.Clean(book.SourcePath)] = book
		if key := titleKey(book.Title); key != "" {
			if _, ok := byTitle[key]; !ok {
				byTitle[key] = book
			}
		}
	}
	failures, err := repo.Failures()
	if err != nil {
		return nil, err
	}
	failedAt := map[string]model.ImportFailure{}
	for _, failure := range failures {
		failedAt[filepath.Clean(failure.SourcePath)] = failure
	}

	cacheDir := opts.CacheDir
	if cacheDir == "" {
		cacheDir = DefaultCacheDir()
	}

	result := &SyncResult{}
	for index, candidate := range books {
		if opts.Limit > 0 && result.Total() >= opts.Limit {
			break
		}
		if opts.OnProgress != nil {
			opts.OnProgress(index+1, len(books), candidate.Title)
		}
		dest := filepath.Join(cacheDir, candidate.CacheName())
		known, knownByPath := byPath[filepath.Clean(dest)]
		// Samma titel i kunskapsbasen räknas som redan processad, även om
		// den importerades från en annan källa.
		if !knownByPath {
			if _, ok := byTitle[titleKey(candidate.Title)]; ok {
				result.Skipped++
				continue
			}
		}
		if opts.MaxFileSize > 0 && candidate.Size > opts.MaxFileSize {
			result.TooLarge++
			continue
		}
		// Ett nyligen misslyckat försök görs om först efter en stund, så
		// att en knapptryckning inte hamrar på samma trasiga bok. Böcker
		// som misslyckades för länge sedan prövas igen.
		if failure, failed := failedAt[filepath.Clean(dest)]; failed && !knownByPath {
			recent := time.Since(failure.FailedAt) < retryFailedAfter
			unchanged := candidate.Updated.IsZero() || !candidate.Updated.After(failure.FailedAt)
			if recent && unchanged {
				result.Waiting++
				continue
			}
		}
		if knownByPath && !opts.Refresh && !serverChangedSince(candidate, known.ImportedAt) {
			result.Skipped++
			continue
		}
		if opts.DryRun {
			book := model.Book{
				Title:      candidate.Title,
				Author:     candidate.Author(),
				SourcePath: dest,
			}
			if knownByPath {
				book.ID = known.ID
				result.Updated = append(result.Updated, ImportResult{Book: book})
			} else {
				result.Imported = append(result.Imported, ImportResult{Book: book})
			}
			continue
		}
		if knownByPath {
			if err := repo.DeleteBook(known.ID); err != nil {
				result.Failed = append(result.Failed, fmt.Errorf("%s: %w", candidate.Title, err))
				continue
			}
		}
		if err := source.Download(ctx, candidate, dest); err != nil {
			result.Failed = append(result.Failed, fmt.Errorf("%s: %w", candidate.Title, err))
			recordFailure(repo, result, candidate, dest, err)
			continue
		}
		imported, err := ImportBook(dest, repo, opts.MaxConcepts)
		if err != nil {
			result.Failed = append(result.Failed, fmt.Errorf("%s: %w", candidate.Title, err))
			recordFailure(repo, result, candidate, dest, err)
			continue
		}
		if err := repo.ClearFailure(dest); err != nil {
			result.Failed = append(result.Failed, err)
		}
		if knownByPath {
			result.Updated = append(result.Updated, *imported)
		} else {
			result.Imported = append(result.Imported, *imported)
		}
	}
	return result, nil
}

// recordFailure sparar en misslyckad import så att den inte prövas igen i
// onödan.
func recordFailure(repo store.Repository, result *SyncResult, book calibreweb.Book, dest string, err error) {
	if recordErr := repo.RecordFailure(model.ImportFailure{
		SourcePath: dest,
		Title:      book.Title,
		Reason:     err.Error(),
		FailedAt:   time.Now(),
	}); recordErr != nil {
		result.Failed = append(result.Failed, recordErr)
	}
}

// serverChangedSince svarar på om boken ändrats på servern efter importen.
func serverChangedSince(book calibreweb.Book, importedAt time.Time) bool {
	if book.Updated.IsZero() {
		return false
	}
	return book.Updated.After(importedAt)
}

// titleKey normaliserar en titel så att samma bok från olika källor
// jämförs lika.
func titleKey(title string) string {
	return strings.Join(strings.Fields(strings.ToLower(title)), " ")
}
