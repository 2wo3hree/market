package store

import (
	"context"
	"net/rpc"
	"time"

	"go.uber.org/zap"

	errors "github.com/market/tools/pkg/helpers"
	"github.com/market/tools/pkg/httptools"
	"httpapi/internal/models"
)

type StoreClient struct {
	Client *rpc.Client
	logger *zap.Logger
}

func NewStoreClient(client *rpc.Client, logger *zap.Logger) StoreClient {
	return &StoreClient{
		Client: client,
		logger: logger,
	}
}

func (s *StoreClient) Search(ctx context.Context, in *models.CategorySearchIn) (*models.CategorySearchOut, error) {

}
