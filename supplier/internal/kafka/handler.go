// package kafka

// import (
// 	"context"
// 	"supplier/internal/models"
// )

// func (s *SupplierService) HandleEvent(ctx context.Context, event Event) error {
// 	switch event.Type {
// 	case "OrderCreated":
// 		return s.handleOrderCreated(ctx, event)
// 	case "OrderStatusChanged":
// 		return s.handleStatusChanged(ctx, event)
// 	default:
// 		return nil // ignore unknown events
// 	}
// }

// func (s *SupplierService) handleOrderCreated(ctx context.Context, event Event) error {
// 	order := models.SupplierOrder{
// 		OrderID:    event.OrderID,
// 		SupplierID: event.SupplierID,
// 		ProductID:  event.Items[0].ProductID,
// 		Quantity:   event.Items[0].Quantity,
// 		Status:     "created",
// 	}
	
// 	if err := s.repo.SaveOrder(ctx, &order); err != nil {
// 		return err
// 	}

// 	// Send notification
// 	return s.sendSupplierNotification(ctx, event)
// }