package main

import (
	"Animator/internal/data"
	"Animator/internal/pipelines/animation_store"
	"Animator/internal/request"
	"Animator/internal/types"
	"context"
	"encoding/json"
	"os"
	"sort"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App struct
type App struct {
	ctx context.Context
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// Fill the animation store frontend side with base entities
func (a *App) InitAnimationStore() []types.EHubEntity {
	pipeline := animation_store.NewPipeline(data.UniverseRanges)
	resultCh := pipeline.Execute()
	entities := <-resultCh

	sort.Slice(entities, func(i, j int) bool {
		return entities[i].ID < entities[j].ID
	})

	return entities
}

// Save user animation to any destination
func (a *App) SaveJSONWithDialog(req request.SaveFileRequest) error {
	filename, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title: "Enregistrer une animation",
		DefaultFilename: func() string {
			if req.Filename != nil && *req.Filename != "" {
				return *req.Filename
			}
			return "animation.json"
		}(),
		Filters: []runtime.FileFilter{
			{DisplayName: "Fichier JSON", Pattern: "*.json"},
		},
	})
	if err != nil || filename == "" {
		return err
	}

	content, err := json.MarshalIndent(req.Data, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(filename, content, 0644)
}
