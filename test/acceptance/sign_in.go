package acceptance

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"

	"github.com/RockLikeAmadeus/go-application-starter/internal/adapters/httpapi"
	"github.com/RockLikeAmadeus/go-application-starter/internal/adapters/httpclient"
	"github.com/RockLikeAmadeus/go-application-starter/internal/adapters/httpclient/apiclient"
	"github.com/RockLikeAmadeus/go-application-starter/internal/adapters/oidc/oidctest"
	"github.com/RockLikeAmadeus/go-application-starter/internal/adapters/storage/memory"
	"github.com/RockLikeAmadeus/go-application-starter/internal/adapters/system"
	"github.com/RockLikeAmadeus/go-application-starter/internal/adapters/workspace"
	"github.com/RockLikeAmadeus/go-application-starter/internal/core/platform/app"
	"github.com/RockLikeAmadeus/go-application-starter/internal/core/platform/domain"
	"github.com/RockLikeAmadeus/go-application-starter/internal/core/platform/ports"
	"github.com/RockLikeAmadeus/go-application-starter/internal/testsupport"
)

// signInDriver is how a scenario signs in and out on a driver running the
// hosted edition. Each signs in with the dev sign-in's identity for a name.
type signInDriver interface {
	// signIn signs in as name, and returns ctx working as that account.
	signIn(ctx context.Context, name string) (context.Context, error)
	// signOut ends the current session, and returns ctx working as no one.
	signOut(ctx context.Context) (context.Context, error)
	// signedInName is the name of the account ctx works as.
	signedInName(ctx context.Context) (string, error)
	// signedOut returns ctx working as someone who hasn't signed in.
	signedOut(ctx context.Context) (context.Context, error)
	// identity is the identity that signing in as name gives the account.
	identity(name string) (domain.Identity, error)
}

// devIdentity is the identity the dev sign-in gives name.
func devIdentity(name string) (domain.Identity, error) {
	return domain.NewIdentity(httpapi.DevIssuer, name, name)
}

// newSignInService builds the sign-in use cases on accounts and sessions,
// driven by the harness's clock.
func (h *harness) newSignInService(accounts ports.AccountRepository, sessions ports.SessionRepository) *app.SignInService {
	return app.NewSignInService(accounts, sessions, memory.NewSignInCodeRepository(), system.Tokens{}, testsupport.NewSequentialIDs("account"), h.clock)
}

// useDirectSignIn signs scenarios in by calling the sign-in use cases on
// accounts and sessions directly, as the dev sign-in would.
func (h *harness) useDirectSignIn(accounts ports.AccountRepository, sessions ports.SessionRepository) {
	h.accounts = accounts
	h.signIn = &directSignIn{service: h.newSignInService(accounts, sessions)}
}

// directSignIn calls ports.SignInService and keeps the current session's
// token. Like the server's session middleware, it works in the workspace of
// the token's account, or in none when the token has no session.
type directSignIn struct {
	service ports.SignInService
	token   string
}

func (d *directSignIn) identity(name string) (domain.Identity, error) { return devIdentity(name) }

func (d *directSignIn) signIn(ctx context.Context, name string) (context.Context, error) {
	identity, err := devIdentity(name)
	if err != nil {
		return ctx, err
	}
	if d.token, err = d.service.SignIn(ctx, identity); err != nil {
		return ctx, err
	}
	return d.inSessionsWorkspace(ctx)
}

func (d *directSignIn) signOut(ctx context.Context) (context.Context, error) {
	if err := d.service.SignOut(ctx, d.token); err != nil {
		return ctx, err
	}
	return d.inSessionsWorkspace(ctx)
}

func (d *directSignIn) signedInName(ctx context.Context) (string, error) {
	account, err := d.service.CurrentAccount(ctx, d.token)
	if err != nil {
		return "", err
	}
	return account.Identity.Name, nil
}

func (d *directSignIn) signedOut(ctx context.Context) (context.Context, error) {
	d.token = ""
	return d.inSessionsWorkspace(ctx)
}

// inSessionsWorkspace returns ctx in the workspace of the token's account,
// or in none when the token has no session.
func (d *directSignIn) inSessionsWorkspace(ctx context.Context) (context.Context, error) {
	account, err := d.service.CurrentAccount(ctx, d.token)
	if errors.Is(err, domain.ErrNoWorkspace) {
		return workspace.WithID(ctx, ""), nil
	}
	if err != nil {
		return ctx, err
	}
	return workspace.WithID(ctx, account.WorkspaceID), nil
}

// browsersOverHTTP keeps each account's session cookie in its own cookie
// jar, as separate browsers do, and points the harness's driving ports at
// the server through the current one. A way of signing in over HTTP embeds
// it and adds signIn and identity.
type browsersOverHTTP struct {
	h       *harness
	baseURL string
	// browsers holds a client, with its own cookie jar, for each name
	// signed in as.
	browsers map[string]*http.Client
	current  *http.Client
}

func newBrowsersOverHTTP(h *harness, baseURL string) browsersOverHTTP {
	return browsersOverHTTP{h: h, baseURL: baseURL, browsers: map[string]*http.Client{}, current: newBrowser(nil)}
}

// newBrowser returns a client keeping cookies in jar, or none when jar is
// nil, that doesn't follow redirects, so a step sees where it was sent.
func newBrowser(jar http.CookieJar) *http.Client {
	return &http.Client{
		Jar:           jar,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

// browserFor returns the browser that signs in as name, with a new cookie
// jar the first time.
func (b *browsersOverHTTP) browserFor(name string) (*http.Client, error) {
	browser, ok := b.browsers[name]
	if !ok {
		jar, err := cookiejar.New(nil)
		if err != nil {
			return nil, err
		}
		browser = newBrowser(jar)
		b.browsers[name] = browser
	}
	return browser, nil
}

func (b *browsersOverHTTP) signOut(ctx context.Context) (context.Context, error) {
	resp, err := b.current.Post(b.baseURL+"/auth/sign-out", "", nil)
	if err != nil {
		return ctx, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusSeeOther {
		return ctx, fmt.Errorf("POST /auth/sign-out: status %d, want %d", resp.StatusCode, http.StatusSeeOther)
	}
	return ctx, nil
}

func (b *browsersOverHTTP) signedInName(ctx context.Context) (string, error) {
	sessions, err := httpclient.NewSessionService(b.baseURL, apiclient.WithHTTPClient(b.current))
	if err != nil {
		return "", err
	}
	session, err := sessions.CurrentSession(ctx)
	if err != nil {
		return "", err
	}
	return session.Name, nil
}

func (b *browsersOverHTTP) signedOut(ctx context.Context) (context.Context, error) {
	return ctx, b.use(newBrowser(nil))
}

// use points the harness's driving ports at the server through browser.
func (b *browsersOverHTTP) use(browser *http.Client) error {
	b.current = browser
	return b.h.driveOverHTTP(b.baseURL, apiclient.WithHTTPClient(browser))
}

// devSignInOverHTTP signs in through the server's dev sign-in form, as a
// browser does.
type devSignInOverHTTP struct {
	browsersOverHTTP
}

func newDevSignInOverHTTP(h *harness, baseURL string) *devSignInOverHTTP {
	return &devSignInOverHTTP{newBrowsersOverHTTP(h, baseURL)}
}

func (d *devSignInOverHTTP) identity(name string) (domain.Identity, error) { return devIdentity(name) }

func (d *devSignInOverHTTP) signIn(ctx context.Context, name string) (context.Context, error) {
	browser, err := d.browserFor(name)
	if err != nil {
		return ctx, err
	}
	resp, err := browser.PostForm(d.baseURL+"/auth/dev", url.Values{"name": {name}})
	if err != nil {
		return ctx, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusSeeOther {
		return ctx, fmt.Errorf("POST /auth/dev: status %d, want %d", resp.StatusCode, http.StatusSeeOther)
	}
	return ctx, d.use(browser)
}

// oidcSignInOverHTTP signs in through the server's OIDC sign-in, as a
// browser does, at a fake sign-in provider that knows a person for each name.
type oidcSignInOverHTTP struct {
	browsersOverHTTP
	provider *oidctest.Provider
	// lastAnswer is the page the latest arrival at the server ended on.
	lastAnswer answer
	// useProvider makes the server talk to the provider as it now is, by
	// discovering it again.
	useProvider func() error
}

func newOIDCSignInOverHTTP(h *harness, baseURL string, provider *oidctest.Provider) *oidcSignInOverHTTP {
	return &oidcSignInOverHTTP{browsersOverHTTP: newBrowsersOverHTTP(h, baseURL), provider: provider}
}

// personNamed is who the fake provider signs in for name.
func personNamed(name string) oidctest.Person {
	return oidctest.Person{Subject: "subject-" + name, Name: name}
}

func (o *oidcSignInOverHTTP) identity(name string) (domain.Identity, error) {
	person := personNamed(name)
	return domain.NewIdentity(o.provider.Issuer(), person.Subject, person.Name)
}

func (o *oidcSignInOverHTTP) signIn(ctx context.Context, name string) (context.Context, error) {
	return o.signInAs(ctx, name, personNamed(name))
}

// signInAs signs in person in the browser kept for browserName.
func (o *oidcSignInOverHTTP) signInAs(ctx context.Context, browserName string, person oidctest.Person) (context.Context, error) {
	browser, err := o.browserFor(browserName)
	if err != nil {
		return ctx, err
	}
	o.provider.SetPerson(person)
	return ctx, o.arrive(browser, o.baseURL+"/auth/sign-in")
}

// createAccount signs in person named name, by the server's sign-up route.
func (o *oidcSignInOverHTTP) createAccount(ctx context.Context, name string) (context.Context, error) {
	browser, err := o.browserFor(name)
	if err != nil {
		return ctx, err
	}
	o.provider.SetPerson(personNamed(name))
	return ctx, o.arrive(browser, o.baseURL+"/auth/sign-up")
}

// cantStartAtSignUp makes the provider stop listing the sign-up prompt, and
// the server discover it again, as it does when it starts.
func (o *oidcSignInOverHTTP) cantStartAtSignUp() error {
	o.provider.SetPromptCreateSupported(false)
	return o.useProvider()
}

// showedFirst checks that the latest request the provider got asked for
// prompt ("create" for its sign-up page, none for its sign-in page).
func (o *oidcSignInOverHTTP) showedFirst(prompt string) error {
	if got := o.provider.LastPrompt(); got != prompt {
		return fmt.Errorf("the provider was asked with prompt %q, want %q", got, prompt)
	}
	return nil
}

// followRedirects gets address with browser and goes wherever the server and
// the provider send it, until an answer that isn't a redirect.
func followRedirects(browser *http.Client, address string) (answer, error) {
	return followRedirectsUntil(browser, address, func(*url.URL) bool { return false })
}

// answer is the last page a browser was given.
type answer struct {
	status int
	body   string
}

// followRedirectsUntil is followRedirects, but it stops without asking for an
// address stop is true for, which it returns as the answer's Location.
func followRedirectsUntil(browser *http.Client, address string, stop func(*url.URL) bool) (answer, error) {
	const maxHops = 10
	for range maxHops {
		resp, err := browser.Get(address)
		if err != nil {
			return answer{}, err
		}
		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			return answer{}, err
		}
		if resp.StatusCode < 300 || resp.StatusCode >= 400 {
			return answer{status: resp.StatusCode, body: string(body)}, nil
		}
		next, err := resp.Location()
		if err != nil {
			return answer{}, err
		}
		if stop(next) {
			return answer{status: resp.StatusCode, body: next.String()}, nil
		}
		address = next.String()
	}
	return answer{}, fmt.Errorf("GET %s: more than %d redirects", address, maxHops)
}

// cancel starts signing in, and at the provider, cancels: the provider sends
// the browser back to the server with an error instead of a code.
func (o *oidcSignInOverHTTP) cancel(ctx context.Context) (context.Context, error) {
	browser, err := o.browserFor("someone who cancels")
	if err != nil {
		return ctx, err
	}
	atProvider, err := followRedirectsUntil(browser, o.baseURL+"/auth/sign-in", func(next *url.URL) bool {
		return strings.HasPrefix(next.String(), o.provider.Issuer())
	})
	if err != nil {
		return ctx, err
	}
	authorize, err := url.Parse(atProvider.body)
	if err != nil {
		return ctx, err
	}
	back, err := url.Parse(authorize.Query().Get("redirect_uri"))
	if err != nil {
		return ctx, err
	}
	back.RawQuery = url.Values{"error": {"access_denied"}, "state": {authorize.Query().Get("state")}}.Encode()
	return ctx, o.arrive(browser, back.String())
}

// comeBackWithoutStarting sends a browser that never started signing in here
// to the callback, as a provider's redirect would.
func (o *oidcSignInOverHTTP) comeBackWithoutStarting(ctx context.Context) (context.Context, error) {
	browser, err := o.browserFor("someone who never started")
	if err != nil {
		return ctx, err
	}
	back := o.baseURL + "/auth/oidc/callback?" + url.Values{"code": {"a-code"}, "state": {"a-state"}}.Encode()
	return ctx, o.arrive(browser, back)
}

// arrive gets address with browser, keeps the answer, and makes browser the
// one the harness drives the server through.
func (o *oidcSignInOverHTTP) arrive(browser *http.Client, address string) error {
	var err error
	if o.lastAnswer, err = followRedirects(browser, address); err != nil {
		return err
	}
	return o.use(browser)
}

// nativeSignInBrowser is a browser that finishes the command line's sign-in
// for a name, which only the ways of signing in over HTTP can do.
type nativeSignInBrowser interface {
	// finishNativeSignIn does what name does in the browser at the address the
	// command line opened: signs in there, if not signed in already. It
	// returns the address on the command line's loopback port that the
	// server sent the browser back to.
	finishNativeSignIn(name, address string) (callback string, err error)
	// showsSignInPage opens address in the browser kept for name, which keeps
	// the session from signing in before, and says whether it is shown the
	// sign-in page (the dev form, or the provider's page) instead of being
	// sent straight back to the command line. It signs no one in.
	showsSignInPage(name, address string) (isShown bool, err error)
}

// returnsToTheCommandLine is whether next is where the server sends the
// browser back to the command line, rather than a page on the server.
func (b *browsersOverHTTP) returnsToTheCommandLine(next *url.URL) bool {
	server, err := url.Parse(b.baseURL)
	return err == nil && next.Host != server.Host && next.Path == "/callback"
}

// reachCommandLine follows the answers from address, as the browser would,
// until the server sends it back to the command line, and returns that address.
func (b *browsersOverHTTP) reachCommandLine(browser *http.Client, address string) (answer, error) {
	return followRedirectsUntil(browser, address, b.returnsToTheCommandLine)
}

// finishNativeSignIn signs in at the dev sign-in form, when the browser is
// shown it.
func (d *devSignInOverHTTP) finishNativeSignIn(name, address string) (string, error) {
	browser, err := d.browserFor(name)
	if err != nil {
		return "", err
	}
	got, err := d.reachCommandLine(browser, address)
	if err != nil {
		return "", err
	}
	if got.status == http.StatusOK && strings.Contains(got.body, `<input name="name"`) {
		resp, err := browser.PostForm(d.baseURL+"/auth/dev",
			url.Values{"name": {name}, "return": {"/auth/native/finish"}})
		if err != nil {
			return "", err
		}
		resp.Body.Close()
		next, err := resp.Location()
		if err != nil {
			return "", err
		}
		if got, err = d.reachCommandLine(browser, next.String()); err != nil {
			return "", err
		}
	}
	return callbackFrom(got)
}

func (d *devSignInOverHTTP) showsSignInPage(name, address string) (bool, error) {
	browser, err := d.browserFor(name)
	if err != nil {
		return false, err
	}
	got, err := d.reachCommandLine(browser, address)
	if err != nil {
		return false, err
	}
	return got.status == http.StatusOK && strings.Contains(got.body, `<input name="name"`), nil
}

func (o *oidcSignInOverHTTP) showsSignInPage(name, address string) (bool, error) {
	browser, err := o.browserFor(name)
	if err != nil {
		return false, err
	}
	got, err := followRedirectsUntil(browser, address, func(next *url.URL) bool {
		return o.returnsToTheCommandLine(next) || strings.HasPrefix(next.String(), o.provider.Issuer())
	})
	if err != nil {
		return false, err
	}
	return strings.HasPrefix(got.body, o.provider.Issuer()), nil
}

// finishNativeSignIn signs in at the fake provider, when the browser is sent
// there.
func (o *oidcSignInOverHTTP) finishNativeSignIn(name, address string) (string, error) {
	browser, err := o.browserFor(name)
	if err != nil {
		return "", err
	}
	o.provider.SetPerson(personNamed(name))
	got, err := o.reachCommandLine(browser, address)
	if err != nil {
		return "", err
	}
	return callbackFrom(got)
}

// callbackFrom is the address on the command line's loopback port that got
// stopped at, or an error when the browser ended on a page instead.
func callbackFrom(got answer) (string, error) {
	if got.status < 300 || got.status >= 400 {
		return "", fmt.Errorf("the browser was not sent back to the command line: status %d: %.80q",
			got.status, got.body)
	}
	return got.body, nil
}
