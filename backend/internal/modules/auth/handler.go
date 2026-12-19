package auth

import (
	"time"

	"github.com/gofiber/fiber/v3"
)

const (
	RefreshCookieName = "krakit_refresh_token"
	RefreshCookiePath = "/auth"
)

type CookieConfig struct {
	Secure   bool
	SameSite string
	MaxAge   time.Duration
}

type Handler struct {
	service   Service
	cookieCfg CookieConfig
}

func NewHandler(service Service, cookieCfg CookieConfig) *Handler {
	return &Handler{
		service:   service,
		cookieCfg: cookieCfg,
	}
}

func (h *Handler) Login(c fiber.Ctx) error {
	req := new(LoginRequest)
	if err := c.Bind().Body(req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "body pada permintaan tidak dapat diparsing")
	}

	pair, err := h.service.Login(req)
	if err != nil {
		return err
	}

	h.setRefreshCookie(c, pair.RefreshToken)

	return c.JSON(fiber.Map{
		"message":    "Berhasil login",
		"token":      pair.AccessToken,
		"token_type": "Bearer",
		"expires_in": pair.ExpiresIn,
		"role":       pair.Role,
	})
}

func (h *Handler) Refresh(c fiber.Ctx) error {
	rawRefresh := c.Cookies(RefreshCookieName)
	pair, err := h.service.Refresh(rawRefresh)
	if err != nil {
		h.clearRefreshCookie(c)
		return err
	}

	h.setRefreshCookie(c, pair.RefreshToken)

	return c.JSON(fiber.Map{
		"message":    "Token diperbarui",
		"token":      pair.AccessToken,
		"token_type": "Bearer",
		"expires_in": pair.ExpiresIn,
		"role":       pair.Role,
	})
}

func (h *Handler) Logout(c fiber.Ctx) error {
	rawRefresh := c.Cookies(RefreshCookieName)
	if err := h.service.Logout(rawRefresh); err != nil {
		h.clearRefreshCookie(c)
		return err
	}

	h.clearRefreshCookie(c)

	return c.JSON(fiber.Map{
		"message": "Berhasil logout",
	})
}

func (h *Handler) setRefreshCookie(c fiber.Ctx, value string) {
	c.Cookie(&fiber.Cookie{
		Name:     RefreshCookieName,
		Value:    value,
		Path:     RefreshCookiePath,
		HTTPOnly: true,
		Secure:   h.cookieCfg.Secure,
		SameSite: h.cookieCfg.SameSite,
		MaxAge:   int(h.cookieCfg.MaxAge.Seconds()),
		Expires:  time.Now().UTC().Add(h.cookieCfg.MaxAge),
	})
}

func (h *Handler) clearRefreshCookie(c fiber.Ctx) {
	c.Cookie(&fiber.Cookie{
		Name:     RefreshCookieName,
		Value:    "",
		Path:     RefreshCookiePath,
		HTTPOnly: true,
		Secure:   h.cookieCfg.Secure,
		SameSite: h.cookieCfg.SameSite,
		MaxAge:   -1,
		Expires:  time.Unix(0, 0).UTC(),
	})
}
