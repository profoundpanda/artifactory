package auth

import (
	"net/http"
	"time"
)

const (
	handoffPurpose        = "handoff"
	contentSessionPurpose = "content-session"
	unlockPurpose         = "unlock"
	handoffTTL            = time.Minute
	contentSessionTTL     = 12 * time.Hour
	unlockTTL             = 7 * 24 * time.Hour
	contentSessionCookie  = "pv_view"
	unlockCookie          = "pv_unlock"
)

// Handoff carries a signed-in user from the app origin to an artifact origin.
// The app origin mints a one-time token; the artifact origin redeems it for its
// own cookie. Artifact origins never see the dashboard session.
type Handoff struct {
	signer  *Signer
	nonces  *Nonces
	cookies Cookies
}

func NewHandoff(s *Signer, n *Nonces, c Cookies) *Handoff {
	return &Handoff{signer: s, nonces: n, cookies: c}
}

type handoffClaims struct {
	UserID string `json:"u"`
	Slug   string `json:"s"`
	Nonce  string `json:"n"`
}

func (h *Handoff) Mint(userID, slug string) (string, error) {
	return h.signer.Sign(handoffPurpose, handoffClaims{UserID: userID, Slug: slug, Nonce: RandomToken("")}, handoffTTL)
}

// Redeem validates a one-time token for slug and returns the user it vouches for.
func (h *Handoff) Redeem(token, slug string) (string, error) {
	var c handoffClaims
	if err := h.signer.Verify(handoffPurpose, token, &c); err != nil {
		return "", err
	}
	if c.Slug != slug || !h.nonces.Use(c.Nonce, 2*handoffTTL) {
		return "", ErrInvalidToken
	}
	return c.UserID, nil
}

type contentClaims struct {
	UserID string `json:"u"`
	Slug   string `json:"s"`
}

func (h *Handoff) SetViewer(w http.ResponseWriter, userID, slug string) error {
	tok, err := h.signer.Sign(contentSessionPurpose, contentClaims{UserID: userID, Slug: slug}, contentSessionTTL)
	if err != nil {
		return err
	}
	h.cookies.Set(w, contentSessionCookie, tok, contentSessionTTL, http.SameSiteLaxMode)
	return nil
}

// Viewer returns the user ID carried by the artifact origin's cookie, if any.
func (h *Handoff) Viewer(r *http.Request, slug string) string {
	var c contentClaims
	if err := h.signer.Verify(contentSessionPurpose, h.cookies.Get(r, contentSessionCookie), &c); err != nil || c.Slug != slug {
		return ""
	}
	return c.UserID
}

func (h *Handoff) ClearViewer(w http.ResponseWriter) { h.cookies.Clear(w, contentSessionCookie) }

type unlockClaims struct {
	ArtifactID string `json:"a"`
	Password   string `json:"h"`
}

// SetUnlocked remembers that this browser entered the artifact's password. The
// password hash is bound in, so changing the password revokes earlier unlocks.
func (h *Handoff) SetUnlocked(w http.ResponseWriter, artifactID, passwordHash string) error {
	tok, err := h.signer.Sign(unlockPurpose, unlockClaims{ArtifactID: artifactID, Password: HashToken(passwordHash)}, unlockTTL)
	if err != nil {
		return err
	}
	h.cookies.Set(w, unlockCookie, tok, unlockTTL, http.SameSiteLaxMode)
	return nil
}

func (h *Handoff) Unlocked(r *http.Request, artifactID, passwordHash string) bool {
	var c unlockClaims
	err := h.signer.Verify(unlockPurpose, h.cookies.Get(r, unlockCookie), &c)
	return err == nil && c.ArtifactID == artifactID && c.Password == HashToken(passwordHash)
}
