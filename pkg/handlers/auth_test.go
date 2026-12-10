package handlers

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/occult/pagode/pkg/routenames"
	"github.com/occult/pagode/pkg/tests"
	"github.com/stretchr/testify/require"
)

func TestAuth__LoginOpensDashboard(t *testing.T) {
	request(t).setRoute(routenames.Dashboard).get().assertStatusCode(http.StatusUnauthorized)

	user, err := tests.CreateUser(c.ORM)
	require.NoError(t, err)

	loginAs(t, user.Email).setRoute(routenames.Dashboard).get().assertStatusCode(http.StatusOK)
}

func loginAs(t *testing.T, email string) *httpRequest {
	r := request(t)
	loginURL, err := url.Parse(srv.URL + c.Web.Reverse(routenames.Login))
	require.NoError(t, err)

	resp, err := r.client.Get(loginURL.String())
	require.NoError(t, err)
	require.NoError(t, resp.Body.Close())

	var csrf string
	for _, ck := range r.client.Jar.Cookies(loginURL) {
		if ck.Name == "XSRF-TOKEN" {
			csrf = ck.Value
		}
	}
	require.NotEmpty(t, csrf, "XSRF-TOKEN cookie after GET /user/login")

	form := url.Values{"email": {email}, "password": {"password"}}
	req, err := http.NewRequest(http.MethodPost, loginURL.String(), strings.NewReader(form.Encode()))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("X-XSRF-TOKEN", csrf)
	resp, err = r.client.Do(req)
	require.NoError(t, err)
	require.NoError(t, resp.Body.Close())
	require.Equal(t, http.StatusOK, resp.StatusCode, "login should redirect to the dashboard and load it")
	return r
}
