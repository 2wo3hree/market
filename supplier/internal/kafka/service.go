// package service

// import (
//     "context"
//     "supplier/internal/kafka"
//     "supplier/internal/models"
//     "supplier/internal/repository"
//     "go.uber.org/zap"
// )

// type SupplierService struct {
//     repo    repository.SupplierRepository
//     producer *kafka.Producer
//     logger  *zap.Logger
// }

// func NewSupplierService(repo repository.SupplierRepository, producer *kafka.Producer, logger *zap.Logger) *SupplierService {
//     return &SupplierService{
//         repo:     repo,
//         producer: producer,
//         logger:   logger,
//     }
// }

// func (s *SupplierService) HandleEvent(ctx context.Context, event kafka.Event) error {
//     // Implement event handling logic
//     switch event.Type {
//     case "OrderCreated":
//         return s.handleOrderCreated(ctx, event)
//     // Add other cases
//     default:
//         return nil
//     }
// }

// func (s *SupplierService) handleOrderCreated(ctx context.Context, event kafka.Event) error {
//     // Implement order creation logic
//     // Use repository to save order
//     // Use producer to send notifications if needed
//     return nil
// }
