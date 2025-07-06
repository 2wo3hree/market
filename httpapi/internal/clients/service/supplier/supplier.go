package supplier

import (
	"context"
	"net/rpc"
	"sync"
	"time"

	errors "github.com/market/tools/pkg/helpers"
	"github.com/market/tools/pkg/httptools"
	"go.uber.org/zap"

	models "httpapi/internal/models/supplier"
)

const (
	maxRetries = 3
	retryDelay = 100 * time.Millisecond
)

type supplierClient struct {
	client    *rpc.Client
	logger    *zap.Logger
	mutex     sync.Mutex
	connected bool
	address   string // store the original connection address for reconnection
}

func NewSupplierClient(client *rpc.Client, logger *zap.Logger, address string) SupplierServices {
	s := &supplierClient{
		client:    client,
		logger:    logger,
		connected: true,
		address:   address,
	}
	
	go s.monitorConnection()
	return s
}

func (c *supplierClient) monitorConnection() {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()
	
	for range ticker.C {
		c.mutex.Lock()
		if !c.connected {
			c.mutex.Unlock()
			continue
		}
		
		var reply struct{}
		err := c.client.Call("HealthService.PingGrpc", struct{}{}, &reply)
		if err != nil {
			c.logger.Warn("RPC connection check failed", zap.Error(err))
			c.connected = false
			c.client.Close()
		}
		c.mutex.Unlock()
	}
}

func (c *supplierClient) ensureConnection() error {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	
	if c.connected {
		return nil
	}
	
	// Try to reconnect
	var err error
	for i := 0; i < maxRetries; i++ {
		c.client, err = rpc.Dial("tcp", c.address)
		if err == nil {
			// Verify connection
			var reply struct{}
			pingErr := c.client.Call("HealthService.PingGrpc", struct{}{}, &reply)
			if pingErr == nil {
				c.connected = true
				c.logger.Info("Successfully reconnected to RPC server")
				return nil
			}
			c.client.Close()
		}
		time.Sleep(retryDelay)
	}
	
	return errors.New("failed to reconnect to RPC server")
}

func (c *supplierClient) callWithRetry(serviceMethod string, args interface{}, reply interface{}) error {
	// First ensure we have a connection
	if err := c.ensureConnection(); err != nil {
		return err
	}
	
	// Try the call with retries
	var lastErr error
	for i := 0; i < maxRetries; i++ {
		c.mutex.Lock()
		err := c.client.Call(serviceMethod, args, reply)
		c.mutex.Unlock()
		
		if err == nil {
			return nil
		}
		
		lastErr = err
		c.mutex.Lock()
		c.connected = false
		if c.client != nil {
			c.client.Close()
		}
		c.mutex.Unlock()
		
		// Try to reconnect
		if i < maxRetries-1 {
			time.Sleep(retryDelay)
			if connErr := c.ensureConnection(); connErr != nil {
				lastErr = connErr
				continue
			}
		}
	}
	
	return lastErr
}

func (c *supplierClient) Search(ctx context.Context, in *models.SupplierSearchIn) (*models.SupplierSearchOut, error) {
	info := "client rpc supplier service search items"

	deadline, ok := ctx.Deadline()
	if !ok || ctx.Err() == context.DeadlineExceeded {
		c.logger.Warn(info, 
			zap.String("error", errors.StatusInvalidArgumentError), 
			zap.Any("in", in))
		return nil, errors.Wrap(errors.StatusDeadlineExceeded, nil)
	}
	in.Timeout = time.Until(deadline) - DefaultDiffTimeout

	ch := make(chan *models.SupplierSearchOut)
	chErr := make(chan error)

	go func() {
		defer close(ch)
		defer close(chErr)
		
		reply := new(models.SupplierSearchOut)
		err := c.callWithRetry("SupplierService.Search", in, reply)
		if err != nil {
			chErr <- err
			return
		}
		ch <- reply
	}()

	return httptools.SelectChannels[models.SupplierSearchOut](ctx, ch, chErr, info, in, c.logger)
}

func (c *supplierClient) Item(ctx context.Context, id int64) (*models.SupplierOut, error) {
	info := "client rpc supplier service get item"

	deadline, ok := ctx.Deadline()
	if !ok || ctx.Err() == context.DeadlineExceeded {
		c.logger.Warn(info, 
			zap.String("error", errors.StatusInvalidArgumentError), 
			zap.Int64("id", id))
		return nil, errors.Wrap(errors.StatusDeadlineExceeded, nil)
	}
	
	timeout := time.Until(deadline) - DefaultDiffTimeout
	in := &models.SupplierItemIn{Id: id, Timeout: timeout}

	ch := make(chan *models.SupplierOut)
	chErr := make(chan error)

	go func() {
		defer close(ch)
		defer close(chErr)
		
		reply := new(models.SupplierOut)
		err := c.callWithRetry("SupplierService.Item", in, reply)
		if err != nil {
			c.logger.Error("Client call failed", zap.Error(err))
			chErr <- err
			return
		}
		ch <- reply
	}()
	
	return httptools.SelectChannels[models.SupplierOut](ctx, ch, chErr, info, in, c.logger)
}

func (c *supplierClient) Create(ctx context.Context, in *models.SupplierCreateIn) (*models.SupplierOut, error) {
	info := "client rpc supplier service create item"

	deadline, ok := ctx.Deadline()
	if !ok || ctx.Err() == context.DeadlineExceeded {
		c.logger.Warn(info, 
			zap.String("error", errors.StatusInvalidArgumentError), 
			zap.Any("in", in))
		return nil, errors.Wrap(errors.StatusDeadlineExceeded, nil)
	}
	in.Timeout = time.Until(deadline) - DefaultDiffTimeout

	ch := make(chan *models.SupplierOut)
	chErr := make(chan error)

	go func() {
		defer close(ch)
		defer close(chErr)
		
		reply := new(models.SupplierOut)
		err := c.callWithRetry("SupplierService.Create", in, reply)
		if err != nil {
			chErr <- err
			return
		}
		ch <- reply
	}()

	return httptools.SelectChannels[models.SupplierOut](ctx, ch, chErr, info, in, c.logger)
}

func (c *supplierClient) Update(ctx context.Context, in *models.SupplierUpdateIn) (*models.SupplierOut, error) {
    info := "client rpc supplier service update item"
    
    // Ensure we have a valid connection
    if err := c.ensureConnection(); err != nil {
        c.logger.Error("RPC connection failed", zap.Error(err))
        return nil, errors.Wrap(errors.StatusInternalError, err)
    }

    // Create context with timeout
    ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
    defer cancel()

    ch := make(chan *models.SupplierOut)
    chErr := make(chan error)

    go func() {
        defer close(ch)
        defer close(chErr)

        reply := new(models.SupplierOut)
        err := c.callWithRetry("SupplierService.Update", in, reply)
        if err != nil {
            chErr <- err
            return
        }
        ch <- reply
    }()

    return httptools.SelectChannels[models.SupplierOut](ctx, ch, chErr, info, in, c.logger)
}

func (c *supplierClient) Delete(ctx context.Context, in *models.SupplierDeleteIn) (*models.SupplierDeleteOut, error) {
	info := "client rpc supplier service delete item"

	deadline, ok := ctx.Deadline()
	if !ok || ctx.Err() == context.DeadlineExceeded {
		c.logger.Warn(info, 
			zap.String("error", errors.StatusInvalidArgumentError), 
			zap.Any("in", in))
		return nil, errors.Wrap(errors.StatusDeadlineExceeded, nil)
	}
	in.Timeout = time.Until(deadline) - DefaultDiffTimeout

	ch := make(chan *models.SupplierDeleteOut)
	chErr := make(chan error)

	go func() {
		defer close(ch)
		defer close(chErr)
		
		reply := new(models.SupplierDeleteOut)
		err := c.callWithRetry("SupplierService.Delete", in, reply)
		if err != nil {
			chErr <- err
			return
		}
		ch <- reply
	}()

	return httptools.SelectChannels[models.SupplierDeleteOut](ctx, ch, chErr, info, in, c.logger)
}
