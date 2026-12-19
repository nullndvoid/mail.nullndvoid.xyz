package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"log"
	"net/url"
	"strings"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/session"
	"golang.org/x/oauth2"

	_ "codeberg.org/nullndvoid/mail/internal"
	a "codeberg.org/nullndvoid/mail/internal/app"
)

const (
	cookieState = "state"
	cookiePKCE  = "pkce"
	cookieNonce = "nonce"
)

func randomString() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return base64.RawURLEncoding.EncodeToString(b)
}

func tempCookie(c fiber.Ctx, name, value string) {
	c.Cookie(&fiber.Cookie{
		Name:     name,
		Value:    value,
		Path:     "/",
		MaxAge:   600,
		HTTPOnly: true,
		Secure:   true,
		SameSite: "Lax",
	})
}

func safeEqual(a, b string) bool {
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}

func Login(c fiber.Ctx) error {
	app, err := a.FetchFromFiber(c)
	if err != nil {
		log.Printf("login: fetch app: %v", err)
		return c.Status(fiber.StatusBadGateway).SendString("Something went wrong trying to login. Please try again in a moment.")
	}

	state, nonce, pkce := randomString(), randomString(), oauth2.GenerateVerifier()
	tempCookie(c, cookieState, state)
	tempCookie(c, cookieNonce, nonce)
	tempCookie(c, cookiePKCE, pkce)

	url := app.OauthCfg.AuthCodeURL(
		state,
		oauth2.S256ChallengeOption(pkce),
		oidc.Nonce(nonce),
	)
	return c.Redirect().To(url)
}

func safeRedirect(p string) string {
	if len(p) == 0 || p[0] != '/' ||
		strings.HasPrefix(p, "//") || strings.Contains(p, `\`) ||
		strings.HasPrefix(p, "/auth/") {
		return "/"
	}
	return p
}

func Callback(c fiber.Ctx) error {
	state := c.Cookies(cookieState)
	nonce := c.Cookies(cookieNonce)
	pkce := c.Cookies(cookiePKCE)

	c.ClearCookie(cookieState, cookieNonce, cookiePKCE)

	qState := c.Query("state")
	if qState == "" || state == "" || !safeEqual(qState, state) {
		return c.Status(fiber.StatusBadRequest).SendString("Invalid state")
	}

	if err := c.Query("error"); err != "" {
		log.Printf("callback: idp error=%q description=%q", err, c.Query("error_description"))
		return c.Status(fiber.StatusUnauthorized).SendString("Login was cancelled or denied")
	}

	code := c.Query("code")
	if code == "" || pkce == "" {
		return c.Status(fiber.StatusBadRequest).SendString("Invalid request")
	}

	app, err := a.FetchFromFiber(c)
	if err != nil {
		log.Printf("callback: fetch app: %v", err)
		return c.Status(fiber.StatusBadGateway).SendString("Something went wrong trying to login. Please try again in a moment.")
	}

	tok, err := app.OauthCfg.Exchange(c.Context(), code, oauth2.VerifierOption(pkce))
	if err != nil {
		log.Printf("callback: token exchange: %v", err)
		return c.Status(fiber.StatusBadGateway).SendString("Token exchange failed")
	}

	raw, ok := tok.Extra("id_token").(string)
	if !ok {
		log.Printf("callback: no id_token in token response")
		return c.Status(fiber.StatusBadGateway).SendString("No id_token")
	}

	idt, err := app.Verifier.Verify(c.Context(), raw)
	if err != nil {
		log.Printf("callback: verify id_token: %v", err)
		return c.Status(fiber.StatusUnauthorized).SendString("Invalid id_token")
	}

	if nonce == "" || !safeEqual(idt.Nonce, nonce) {
		return c.Status(fiber.StatusUnauthorized).SendString("Nonce mismatch")
	}

	var claims struct {
		Sub               string `json:"sub"`
		PreferredUsername string `json:"preferred_username"`
		Name              string `json:"name"`
	}
	if err := idt.Claims(&claims); err != nil || claims.Sub == "" {
		log.Printf("callback: claims: %v", err)
		return c.Status(fiber.StatusInternalServerError).SendString("Bad claims")
	}

	sess := session.FromContext(c)
	if sess == nil {
		log.Printf("callback: session middleware not mounted")
		return c.Status(fiber.StatusInternalServerError).SendString("Session error")
	}

	if err := app.Users.StoreLogin(c.Context(), claims.Sub, claims.PreferredUsername, claims.Name); err != nil {
		log.Printf("callback: %v", err)
		return c.Status(fiber.StatusInternalServerError).SendString("Login failed")
	}

	if err := sess.Regenerate(); err != nil {
		log.Printf("callback: regenerate session: %v", err)
		return c.Status(fiber.StatusInternalServerError).SendString("Session error")
	}

	sess.Set("user_sub", claims.Sub)
	sess.Set("user_display_name", claims.PreferredUsername)
	sess.Set("user_name", claims.Name)

	dest := "/"
	if v, ok := sess.Get("auth_redirect_path").(string); ok {
		dest = safeRedirect(v)
	} else {
		log.Printf("callback: auth_redirect_path was invalid %s. Reset to /", v)
	}

	return c.Redirect().To(dest)
}

func Logout(c fiber.Ctx) error {
	app, err := a.FetchFromFiber(c)
	if err != nil {
		log.Printf("logout: fetch app: %v", err)
		return c.Status(fiber.StatusBadGateway).SendString("Logout failed")
	}

	sess := session.FromContext(c)
	idt, _ := sess.Get("id_token").(string)
	if err := sess.Destroy(); err != nil {
		log.Printf("logout: destroy session: %v", err)
	}

	logged_out_url := app.Config.Site.BaseURL + "/logged_out"

	// Fallback if the IDP doesn't support sign out.
	if app.EndSessionEndpoint == "" || idt == "" {
		return c.Redirect().To("/logged_out")
	}

	q := url.Values{}

	q.Set("id_token_hint", idt)
	q.Set("post_logout_redirect_uri", logged_out_url)

	return c.Redirect().To(app.EndSessionEndpoint + "?" + q.Encode())
}
