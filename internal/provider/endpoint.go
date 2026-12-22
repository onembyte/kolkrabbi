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
	if u, readable := pastTheCredential(baseURL); readable {
		return fmt.Errorf("the base URL for %s carries a username or password; %s", u.Host, why)
	}
	u, err := url.Parse(baseURL)
	if (err != nil || u.Host == "" || u.User != nil) && strings.Contains(baseURL, "@") {
		return errors.New("the base URL looks like it carries a username or password; " + why)
	}
	return nil
}

// ShownEndpoint is an address as it may be shown to its owner: the address
// itself, or with "…" where its username and password are, or "(hidden)" when
// where they end cannot be told.
func ShownEndpoint(baseURL string) string {
	if RefuseCredentialedEndpoint(baseURL) == nil {
		return baseURL
	}
	u, readable := pastTheCredential(baseURL)
	if !readable {
		return "(hidden)"
	}
	return strings.Replace(u.String(), "//", "//…@", 1)
}

// pastTheCredential is a credentialed address without its username and password,
// when it is certain where they end. A second @ says that the first one may have
// been part of the password, and then the host is too.
func pastTheCredential(baseURL string) (*url.URL, bool) {
	u, err := url.Parse(baseURL)
	if err != nil || u.User == nil {
		return nil, false
	}
	u.User = nil
	return u, !strings.Contains(u.String(), "@")
}
