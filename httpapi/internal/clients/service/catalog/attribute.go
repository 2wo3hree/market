package catalog

import (
	"context"
	"httpapi/internal/models"
	"net/rpc"
)

type attributeClient struct {
	rpc *rpc.Client
}

func NewAttributeClient(rpc *rpc.Client) AttributeServices {
	return &attributeClient{rpc: rpc}
}

func (c *attributeClient) Search(ctx context.Context, in *models.AttributeSearchIn) (*models.AttributeSearchOut, error) {
	var out models.AttributeSearchOut
	err := c.rpc.Call("AttributeService.Search", in, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *attributeClient) Item(ctx context.Context, in *models.AttributeItemIn) (*models.AttributeOut, error) {
	var out models.AttributeOut
	err := c.rpc.Call("AttributeService.Item", in, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *attributeClient) Create(ctx context.Context, in *models.AttributeCreateIn) (*models.AttributeOut, error) {
	var out models.AttributeOut
	err := c.rpc.Call("AttributeService.Create", in, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *attributeClient) Update(ctx context.Context, in *models.AttributeUpdateIn) (*models.AttributeOut, error) {
	var out models.AttributeOut
	err := c.rpc.Call("AttributeService.Update", in, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *attributeClient) Delete(ctx context.Context, in *models.AttributeDeleteIn) (*models.AttributeDeleteOut, error) {
	var out models.AttributeDeleteOut
	err := c.rpc.Call("AttributeService.Delete", in, &out)
	return &out, err
}
