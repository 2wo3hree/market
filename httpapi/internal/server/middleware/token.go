package middleware

//
//import (
//	"log/slog"
//	"net/http"
//
//	"github.com/gofiber/fiber/v2"
//	"github.com/golang-jwt/jwt/v5"
//	"httpapi/internal/tools"
//	errors "httpapi/pkg/tools/helpers"
//)
//
//// TokenMiddleware fore extract token
//type TokenMiddleware struct {
//	usersRepo repository.UsersRepository
//	cfg       *config.TokenConfig
//	logger    *slog.Logger
//}
//
//// NewMiddleware - конструктор Middleware
//func NewMiddleware(usersRepo repository.UsersRepository, cfg *config.TokenConfig, logger *slog.Logger) *TokenMiddleware {
//	return &TokenMiddleware{
//		usersRepo: usersRepo,
//		cfg:       cfg,
//		logger:    logger,
//	}
//}
//
//// ExtractToken - извлекает информацию о user из внешней системы авторизации
//func (mw *TokenMiddleware) ExtractToken() func(c *fiber.Ctx) error {
//	return func(c *fiber.Ctx) error {
//		tokenString := c.Get("Authorization")
//		token, _, err := new(jwt.Parser).ParseUnverified(tokenString, jwt.MapClaims{})
//		if err != nil {
//			mw.logger.Error("error forbidden: no jwt token found", "error", err, "value", token)
//			return errors.Wrapf(err, "%s:%d", "error forbidden", fiber.StatusForbidden)
//		}
//
//		claims, ok := token.Claims.(jwt.MapClaims)
//		if !ok {
//			mw.logger.Error("error forbidden: no claims found", "error", err, "value", claims)
//			return errors.Wrapf(err, "%s:%d", "error forbidden", fiber.StatusForbidden)
//		}
//
//		externalId, ok := claims["id"].(string)
//		if !ok || externalId == "" {
//			mw.logger.Error("error extracting external id from token", "error", err, "value", externalId)
//			return errors.Wrapf(err, "%s:%d", "error unauthorized", fiber.StatusUnauthorized)
//		}
//		externalType, ok := claims["type"].(string)
//		if !ok || externalType == "" {
//			mw.logger.Error("error extracting type from token", "error", err, "value", externalType)
//			return errors.Wrapf(err, "%s:%d", "error unauthorized", http.StatusUnauthorized)
//		}
//
//		ctx := c.Context()
//		item, err := mw.usersRepo.Item(ctx, externalId, externalType)
//		if err != nil {
//			mw.logger.Error("internal item error", "error", err, "id", externalId, "type", externalType)
//			return errors.ErrInternalError
//		}
//
//		if item == nil {
//			item, err = mw.usersRepo.Create(ctx, dto.ToModel(externalId, externalType))
//			if err != nil {
//				mw.logger.Error("internal create error", "error", err, "id", externalId, "type", externalType)
//				return argoerr.ErrInternalError
//			}
//		}
//		c.Locals(tools.USER_INFO_KEY, item)
//
//		return c.Next()
//	}
//}
