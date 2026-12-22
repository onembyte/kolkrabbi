package provider

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
)

// RefuseCredentialedEndpoint rejects a base URL that carries userinfo --
// https://token@host or https://user:password@host. net/http would send it as
// Basic auth on every request to whatever host the URL names; it sits in shell
// history, in `ps`, and in config in clear; and it is not how kolk holds a
// credential. The error names the host and never the credential, and says
// where a key belongs. Anything else about the URL is left to the caller.
//
// A password can break the URL it sits in ('#', '%', '/'), and an address with
// no scheme is not read as one, so an address with no readable host is refused
// for any @ in it, without naming a host that may be part of the password. One
// case is not told apart: a password that starts with digits and then a '/',
// '?' or '#' reads as a port and a path, and gateways do use @ in paths.
func RefuseCredentialedEndpoint(baseURL string) error {
	const why = "kolk refuses it: " +
		"net/http would send it as Basic auth on every request, and it would sit in shell history and config in clear. " +
		"Give the URL without credentials. A key for kolk belongs in /key; an endpoint's own token belongs in its own login"
	u, err := url.Parse(baseURL)
	if err == nil && u.User != nil {
		return fmt.Errorf("the base URL for %s carries a username or password; %s", u.Host, why)
	}
	if (err != nil || u.Host == "") && strings.Contains(baseURL, "@") {
		return errors.New("the base URL looks like it carries a username or password; " + why)
	}
	return nil
}
