package main

import (
	"Animator/internal/data"
	"Animator/internal/pipelines/animation_store"
	luminaxroutermessage "Animator/internal/pipelines/luminax_router_message"
	savejsonwithdialog "Animator/internal/pipelines/save_json_with_dialog"
	"Animator/internal/request"
	"Animator/internal/types"
	"context"
	"sort"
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
	return savejsonwithdialog.NewPipeline(a.ctx, req).Execute()
}

func (a *App) SendToLuminaxRouter(entities []types.EHubEntity) error {
	return luminaxroutermessage.NewPipeline(entities).Execute()
}
