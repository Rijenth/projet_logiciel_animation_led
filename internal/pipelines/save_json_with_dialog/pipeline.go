package savejsonwithdialog

import (
	"Animator/internal/request"
	"context"
	"encoding/json"
	"os"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type Pipeline struct {
	Ctx context.Context
	Req request.SaveFileRequest
}

func NewPipeline(ctx context.Context, req request.SaveFileRequest) *Pipeline {
	return &Pipeline{
		Ctx: ctx,
		Req: req,
	}
}

func (p *Pipeline) Execute() error {
	filename, err := runtime.SaveFileDialog(p.Ctx, runtime.SaveDialogOptions{
		Title: "Enregistrer une animation",
		DefaultFilename: func() string {
			if p.Req.Filename != nil && *p.Req.Filename != "" {
				return *p.Req.Filename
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

	content, err := json.MarshalIndent(p.Req.Data, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(filename, content, 0644)
}
