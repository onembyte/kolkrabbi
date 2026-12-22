package provider

import (
	"errors"
	"fmt"
	"net/netip"
	"net/url"
	"strings"
)

// CarriesCredential reports whether an address has a username or a password in
// it.
//
// A password can break the URL it sits in ('#', '%', '/'), and an address with
// no scheme is not read as one, so in an address with no readable host any @
// counts. A password that starts with digits and then a '/', '?' or '#' leaves
// one that reads well, with the username for a host and those digits for a port.
// Gateways do use @ in paths, so an @ behind the host counts only when the host
// is a name without a dot, as a username is, or a name with a port when what
// follows the @ is a host as well. That takes in a machine on the local network
// with an @ in its path, and a mail address in the path of a gateway that has a
// port; both can be written %40.
func CarriesCredential(address string) bool {
	u, err := url.Parse(address)
	switch {
	case !strings.Contains(address, "@"):
		return false
	case err != nil || u.Host == "" || u.User != nil:
		return true
	}
	host := u.Hostname()
	switch {
	case strings.EqualFold(host, "localhost") || isIP(host):
		return false
	case !strings.Contains(host, "."):
		return true
	}
	return strings.Contains(u.Host, ":") && beginsWithAHost(address[strings.LastIndex(address, "@")+1:])
}

// isIP reads an address with a zone as well, as in fe80::1%en0.
func isIP(host string) bool {
	_, err := netip.ParseAddr(host)
	return err == nil
}

// beginsWithAHost reports whether text begins with what can only be a host: an
// IP address, localhost, a name with a dot that ends in a letter, as a version
// does not, or any name with a port.
func beginsWithAHost(text string) bool {
	u, err := url.Parse("//" + text)
	if err != nil || u.Hostname() == "" {
		return false
	}
	host := u.Hostname()
	last := host[len(host)-1] | 0x20
	return u.Port() != "" || isIP(host) || strings.EqualFold(host, "localhost") ||
		strings.Contains(host, ".") && 'a' <= last && last <= 'z'
}

// RefuseCredentialedEndpoint rejects a base URL that carries userinfo --
// https://token@host or https://user:password@host. net/http would send it as
// Basic auth on every request to whatever host the URL names; it sits in shell
// history, in `ps`, and in config in clear; and it is not how kolk holds a
// credential. The error never holds the credential, names the host only when that
// is certain not to be a part of it, and says where a key belongs. Anything else
// about the URL is left to the caller.
func RefuseCredentialedEndpoint(baseURL string) error {
	if !CarriesCredential(baseURL) {
		return nil
	}
	const why = "kolk refuses it: " +
		"net/http would send it as Basic auth on every request, and it would sit in shell history and config in clear. " +
		"Give the URL without credentials. A key for kolk belongs in /key; an endpoint's own token belongs in its own login"
	if u, readable := pastTheCredential(baseURL); readable {
		return fmt.Errorf("the base URL for %s carries a username or password; %s", u.Host, why)
	}
	return errors.New("the base URL looks like it carries a username or password; " + why +
		". If the @ is part of the path, write it as %40")
}

// ShownEndpoint is an address as it may be shown to its owner: the address
// itself, or with "…" where its username and password are, or "(hidden)" when
// where they end cannot be told.
func ShownEndpoint(baseURL string) string {
	if !CarriesCredential(baseURL) {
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
