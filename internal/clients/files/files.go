package files

import (
	"context"
	"net/http"

	"github.com/ThreeDotsLabs/go-event-driven/v2/common/clients/files"
	"github.com/therenotomorrow/edd/internal/clients"
)

const (
	serviceName = "files"
)

type Client struct {
	engine files.ClientWithResponsesInterface
}

func New(engine files.ClientWithResponsesInterface) *Client {
	return &Client{engine: engine}
}

func (cli *Client) SaveFile(ctx context.Context, request *clients.SaveFileRequest) error {
	log := clients.LogFromContext(ctx, serviceName, "SaveFile")

	resp, err := cli.engine.PutFilesFileIdContentWithTextBodyWithResponse(ctx,
		request.Filename,
		request.Content,
	)
	if err != nil {
		log.Error("request error", "error", err)

		return clients.ErrInvalidRequest.Because(err)
	}

	switch resp.StatusCode() {
	case http.StatusOK, http.StatusConflict:
		return nil
	default:
		log.Error("response error", "status", resp.StatusCode(), "response", string(resp.Body))

		return clients.ErrInvalidResponse
	}
}
