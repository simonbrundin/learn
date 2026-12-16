// Package learn innehåller importpipeline och återuppbyggning av kunskapsgrafen.
package learn

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/simon/repo-template/internal/epub"
	"github.com/simon/repo-template/internal/knowledge"
	"github.com/simon/repo-template/internal/model"
	"github.com/simon/repo-template/internal/store"
)

// ImportResult beskriver resultatet av en bokimport.
type ImportResult struct {
	Book     model.Book
	Chapters []model.Chapter
	Concepts []model.Concept
	Edges    int
}

// Summary ger en kort sammanfattning av importen.
func (r *ImportResult) Summary() string {
	return fmt.Sprintf("%s – %d kapitel, %d koncept, %d relationer",
		r.Book.Title, len(r.Chapters), len(r.Concepts), r.Edges)
}

// ImportBook parsar en e-pub, extraherar kunskap och sparar allt i databasen.
func ImportBook(path string, repo store.Repository, maxConcepts int) (*ImportResult, error) {
	parsed, err := epub.Parse(path)
	if err != nil {
		return nil, err
	}

	absolute, absErr := filepath.Abs(path)
	if absErr != nil {
		absolute = path
	}

	book := model.Book{
		Title:       parsed.Title(),
		Author:      parsed.Author(),
		SourcePath:  absolute,
		Language:    parsed.Metadata.Language,
		Description: parsed.Metadata.Description,
		ImportedAt:  time.Now(),
	}
	if book.Title == "" {
		book.Title = strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	}
	if err := repo.AddBook(&book); err != nil {
		return nil, err
	}

	var chapters []model.Chapter
	for index, episode := range parsed.Episodes {
		chapter := model.Chapter{
			BookID: book.ID,
			Index:  index,
			Title:  episode.Title,
			Text:   episode.Text,
		}
		if err := repo.AddChapter(&chapter); err != nil {
			return nil, err
		}
		chapters = append(chapters, chapter)
	}

	extractor := knowledge.NewConceptExtractor(maxConcepts)
	concepts := extractor.Extract(parsed.Episodes, book.ID)
	for i := range concepts {
		concepts[i].ChapterID = chapterFor(concepts[i], chapters).ID
	}
	if err := repo.AddConcepts(concepts); err != nil {
		return nil, err
	}

	graph := knowledge.NewGraph()
	graph.BuildFromContexts(concepts, extractor.Contexts(), book.ID)
	for _, edge := range graph.Edges() {
		if err := repo.AddEdge(edge); err != nil {
			return nil, err
		}
	}

	return &ImportResult{
		Book:     book,
		Chapters: chapters,
		Concepts: concepts,
		Edges:    len(graph.Edges()),
	}, nil
}

// ReextractBook bygger om bokens koncept och graf från de kapitel som
// redan finns i databasen. Det används när extraktionen förbättrats och
// böckerna inte ska behöva laddas ner igen.
func ReextractBook(bookID int64, repo store.Repository, maxConcepts int) (int, error) {
	chapters, err := repo.Chapters(bookID)
	if err != nil {
		return 0, err
	}
	if len(chapters) == 0 {
		return 0, nil
	}
	episodes := make([]model.Episode, 0, len(chapters))
	for _, chapter := range chapters {
		episodes = append(episodes, model.Episode{
			Index: chapter.Index,
			Title: chapter.Title,
			Text:  chapter.Text,
		})
	}
	extractor := knowledge.NewConceptExtractor(maxConcepts)
	concepts := extractor.Extract(episodes, bookID)
	for i := range concepts {
		concepts[i].ChapterID = chapterFor(concepts[i], chapters).ID
	}
	// Koncepten måste sparas först så att grafen kan använda deras
	// databas-id:n.
	if err := repo.ReplaceConcepts(bookID, concepts, nil); err != nil {
		return 0, err
	}
	graph := knowledge.NewGraph()
	graph.BuildFromContexts(concepts, extractor.Contexts(), bookID)
	for _, edge := range graph.Edges() {
		if err := repo.AddEdge(edge); err != nil {
			return 0, err
		}
	}
	return len(concepts), nil
}

// ReextractAll bygger om alla böckers koncept. Antalet ombyggda böcker
// och antalet misslyckade returneras.
func ReextractAll(repo store.Repository, maxConcepts int) (int, int, error) {
	books, err := repo.ListBooks()
	if err != nil {
		return 0, 0, err
	}
	done, failed := 0, 0
	for _, book := range books {
		if _, err := ReextractBook(book.ID, repo, maxConcepts); err != nil {
			failed++
			continue
		}
		done++
	}
	return done, failed, nil
}

// chapterFor väljer det kapitel där konceptet nämns oftast, med fallback
// till ett proportionellt kapitel.
func chapterFor(concept model.Concept, chapters []model.Chapter) model.Chapter {
	if len(chapters) == 0 {
		return model.Chapter{}
	}
	for _, chapter := range chapters {
		if strings.Contains(strings.ToLower(chapter.Title), strings.ToLower(concept.Name)) {
			return chapter
		}
	}
	index := len(chapters) / 2
	if index >= len(chapters) {
		index = len(chapters) - 1
	}
	return chapters[index]
}

// BuildGraph bygger en kunskapsgraf från det som ligger i databasen.
func BuildGraph(repo store.Repository, bookID int64) (*knowledge.Graph, error) {
	concepts, err := repo.Concepts(bookID)
	if err != nil {
		return nil, err
	}
	edges, err := repo.Edges(bookID)
	if err != nil {
		return nil, err
	}
	graph := knowledge.NewGraph()
	for _, concept := range concepts {
		graph.AddNode(concept)
	}
	for _, edge := range edges {
		graph.AddEdge(edge.SourceID, edge.TargetID, edge.Relation, edge.Weight, edge.BookID)
	}
	return graph, nil
}
