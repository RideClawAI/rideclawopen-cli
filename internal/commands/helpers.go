package commands

import (
	"context"
	"net/http"
	"os"

	"github.com/rideclaw/rideclaw-cli/internal/client"
	"github.com/rideclaw/rideclaw-cli/internal/output"
)

func callAPI(ctx context.Context, method, path string, body any) error {
	cfg, err := client.LoadConfig()
	if err != nil {
		return err
	}
	cli := client.New(cfg.BaseURL, cfg.Token, debug)
	resp, err := cli.Call(ctx, method, path, body)
	if err != nil {
		return err
	}
	return output.Print(os.Stdout, resp.Data, outputFormat)
}

func postAPI(ctx context.Context, path string, body any) error {
	return callAPI(ctx, http.MethodPost, path, body)
}

func getAPI(ctx context.Context, path string) error {
	return callAPI(ctx, http.MethodGet, path, nil)
}
