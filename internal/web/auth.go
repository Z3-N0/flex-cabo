package web

import (
	"net/http"
	"regexp"
	"unicode/utf8"

	"github.com/Z3-N0/flex-cabo/internal/apperr"
	"github.com/Z3-N0/flex-cabo/internal/apperr/errcode"
	"github.com/Z3-N0/flex-cabo/internal/auth"
	"github.com/Z3-N0/flex-cabo/internal/web/session"
)

const (
	minPassword = 12
	maxPassword = 128     // caps hashing work per request
	maxFormBody = 4 << 10 // 4 KiB is plenty for a name and a password
)

var validName = regexp.MustCompile(`^[A-Za-z0-9_-]{3,20}$`)

// authForm is the data for the login and register pages. Errors holds i18n
// message IDs, keyed by field ("name", "password") or "form" for the whole form.
type authForm struct {
	Name   string
	Errors map[string]string
}

func (f *authForm) fail(field, msgID string) {
	if f.Errors == nil {
		f.Errors = map[string]string{}
	}
	f.Errors[field] = msgID
}

// readAuthForm parses name and password from a POST body. The password is
// never echoed back into the form.
func readAuthForm(w http.ResponseWriter, r *http.Request) (authForm, string, bool) {
	r.Body = http.MaxBytesReader(w, r.Body, maxFormBody)
	if err := r.ParseForm(); err != nil {
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return authForm{}, "", false
	}
	return authForm{Name: r.PostForm.Get("name")}, r.PostForm.Get("password"), true
}

func (a *app) loginPage(w http.ResponseWriter, r *http.Request) {
	a.views.page(w, r, "login", http.StatusOK, authForm{})
}

func (a *app) registerPage(w http.ResponseWriter, r *http.Request) {
	a.views.page(w, r, "register", http.StatusOK, authForm{})
}

// login checks name + password and starts a session. Every failure shows the
// same message, and an unknown name still costs one argon2 run, so neither
// the text nor the timing reveals which names exist.
func (a *app) login(w http.ResponseWriter, r *http.Request) {
	form, pw, ok := readAuthForm(w, r)
	if !ok {
		return
	}
	ctx := r.Context()

	u, err := a.store.UserByName(ctx, form.Name)
	switch {
	case apperr.IsKind(err, errcode.ENotFound):
		auth.VerifyDummy(pw)
		form.fail("form", "login.failed")
		a.views.page(w, r, "login", http.StatusUnprocessableEntity, form)
		return
	case err != nil:
		a.serverError(w, r, err)
		return
	}

	match, err := auth.Verify(pw, u.PwHash)
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	if !match {
		form.fail("form", "login.failed")
		a.views.page(w, r, "login", http.StatusUnprocessableEntity, form)
		return
	}

	a.startSession(w, r, u.ID, u.Name)
}

// register validates the form, creates the account and logs the user in.
func (a *app) register(w http.ResponseWriter, r *http.Request) {
	form, pw, ok := readAuthForm(w, r)
	if !ok {
		return
	}

	if !validName.MatchString(form.Name) {
		form.fail("name", "form.name.invalid")
	}
	switch n := utf8.RuneCountInString(pw); {
	case n < minPassword:
		form.fail("password", "form.password.tooShort")
	case n > maxPassword:
		form.fail("password", "form.password.tooLong")
	}
	if form.Errors != nil {
		a.views.page(w, r, "register", http.StatusUnprocessableEntity, form)
		return
	}

	u, err := a.store.CreateUser(r.Context(), form.Name, auth.Hash(pw))
	switch {
	case apperr.IsKind(err, errcode.EConflict):
		form.fail("name", "form.name.taken")
		a.views.page(w, r, "register", http.StatusUnprocessableEntity, form)
		return
	case err != nil:
		a.serverError(w, r, err)
		return
	}

	a.startSession(w, r, u.ID, u.Name)
}

// startSession creates a NEW session (never reusing an ID from before login,
// so a planted ID can't become logged in) and goes to the lobby.
func (a *app) startSession(w http.ResponseWriter, r *http.Request, userID int64, name string) {
	s := a.sessions.Create(userID, name)
	a.sessions.SetCookie(w, s)
	redirect(w, r, "/lobby")
}

// logout ends the session. It's POST-only, so another site can't log you out
// with a link or an <img>.
func (a *app) logout(w http.ResponseWriter, r *http.Request) {
	if s, ok := session.FromContext(r.Context()); ok {
		a.sessions.Destroy(s.ID)
	}
	session.ClearCookie(w)
	redirect(w, r, "/")
}
