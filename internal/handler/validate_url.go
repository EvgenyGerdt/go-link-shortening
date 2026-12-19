package handler

import (
	"errors"
	"net/url"
)

func validateURL(value string) (string, error) {
	link, err := url.Parse(value)

	if err != nil {
		return "", err
	}

	if link.Scheme != "http" && link.Scheme != "https" {
		return "", errors.New("scheme must be http or https")
	}

	if link.Hostname() == "" {
		return "", errors.New("hostname is empty")
	}

	return link.String(), nil
}
