package api

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/simon/repo-template/internal/calibreweb"
	"github.com/simon/repo-template/internal/learn"
	"github.com/simon/repo-template/internal/store"
)

// SyncStatus beskriver en synk av webbiblioteket.
type SyncStatus struct {
	Running     bool       `json:"running"`
	StartedAt   *time.Time `json:"started_at,omitempty"`
	FinishedAt  *time.Time `json:"finished_at,omitempty"`
	Summary     string     `json:"summary"`
	Imported    []string   `json:"imported"`
	Updated     []string   `json:"updated"`
	Skipped     int        `json:"skipped"`
	Waiting     int        `json:"waiting"`
	TooLarge    int        `json:"too_large"`
	Failed      []string   `json:"failed"`
	Error       string     `json:"error,omitempty"`
	Processed   int        `json:"processed"`
	Total       int        `json:"total"`
	Current     string     `json:"current"`
	Reextracted int        `json:"reextracted"`
}

// syncManager kör en synk i bakgrunden och håller reda på läget.
//
// Synken kan ta flera minuter när många böcker hämtas. Därför startar
// POST /sync jobbet och svarar direkt; klienten följer läget med GET /sync.
type syncManager struct {
	mu        sync.Mutex
	running   bool
	status    SyncStatus
	newSource func() (learn.BookSource, error)
	opts      learn.SyncOptions
}

// newSyncManager skapar en synk som hämtar från Calibre-Web.
func newSyncManager() *syncManager {
	return &syncManager{
		newSource: func() (learn.BookSource, error) {
			client, err := calibreweb.FromEnv()
			if err != nil {
				return nil, err
			}
			return client, nil
		},
		opts: learn.SyncOptions{
			MaxConcepts: 60,
			MaxFileSize: 150 * 1024 * 1024,
		},
	}
}

// start markerar att en synk pågår. Den svarar false om en redan kör.
func (m *syncManager) start() (SyncStatus, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.running {
		return m.status, false
	}
	now := time.Now()
	m.running = true
	m.status = SyncStatus{
		Running:   true,
		StartedAt: &now,
		Imported:  []string{},
		Updated:   []string{},
		Failed:    []string{},
	}
	return m.status, true
}

// snapshot ger en kopia av läget.
func (m *syncManager) snapshot() SyncStatus {
	m.mu.Lock()
	defer m.mu.Unlock()
	status := m.status
	status.Imported = append([]string{}, m.status.Imported...)
	status.Updated = append([]string{}, m.status.Updated...)
	status.Failed = append([]string{}, m.status.Failed...)
	return status
}

// run genomför synken och sparar resultatet.
func (m *syncManager) run(repo store.Repository) {
	defer func() {
		m.mu.Lock()
		m.running = false
		finished := time.Now()
		m.status.Running = false
		m.status.FinishedAt = &finished
		m.mu.Unlock()
	}()

	// Nya extraktionsregler ska gälla även böcker som redan finns, utan
	// att de laddas ner igen.
	reextracted, failedReextract, reErr := learn.ReextractAll(repo, m.opts.MaxConcepts)
	source, err := m.newSource()
	if err != nil {
		m.fail(err)
		return
	}
	opts := m.opts
	opts.OnProgress = func(processed, total int, title string) {
		m.mu.Lock()
		defer m.mu.Unlock()
		m.status.Processed = processed
		m.status.Total = total
		m.status.Current = title
	}
	result, err := learn.SyncCalibreWeb(context.Background(), source, repo, opts)
	if err != nil {
		m.fail(err)
		return
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	m.status.Summary = result.Summary()
	if reErr != nil {
		m.status.Failed = append(m.status.Failed, reErr.Error())
	}
	if failedReextract > 0 {
		m.status.Failed = append(m.status.Failed, fmt.Sprintf("%d böcker kunde inte analyseras om", failedReextract))
	}
	if reextracted > 0 {
		m.status.Summary += fmt.Sprintf(", %d om-analyserade", reextracted)
	}
	m.status.Reextracted = reextracted
	m.status.Skipped = result.Skipped
	m.status.Waiting = result.Waiting
	m.status.TooLarge = result.TooLarge
	m.status.Imported = titles(result.Imported)
	m.status.Updated = titles(result.Updated)
	for _, failure := range result.Failed {
		m.status.Failed = append(m.status.Failed, failure.Error())
	}
}

// fail sparar ett fel som avbröt hela synken.
func (m *syncManager) fail(err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.status.Error = err.Error()
	m.status.Summary = "Synken misslyckades"
	m.status.Failed = append(m.status.Failed, err.Error())
}

// titles plockar ut titlarna från importerade böcker.
func titles(imported []learn.ImportResult) []string {
	list := make([]string, 0, len(imported))
	for _, item := range imported {
		list = append(list, item.Book.Title)
	}
	return list
}

// StartBookSync godoc
// @Summary		Synka böcker från Calibre-Web
// @Description	Hämtar nya e-puber från books.simonbrundin.com i bakgrunden
// @Tags			books
// @Produce		json
// @Success		202	{object}	SyncStatus
// @Router			/sync [post]
func (h *Handlers) StartBookSync(c *gin.Context) {
	status, started := h.sync.start()
	if started {
		go h.sync.run(h.repo)
	}
	c.JSON(http.StatusAccepted, status)
}

// BookSyncStatus godoc
// @Summary		Läge för boksynken
// @Description	Resultatet av den senaste synken
// @Tags			books
// @Produce		json
// @Success		200	{object}	SyncStatus
// @Router			/sync [get]
func (h *Handlers) BookSyncStatus(c *gin.Context) {
	c.JSON(http.StatusOK, h.sync.snapshot())
}
