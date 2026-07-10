package auth

import (
	"fmt"
)

type authentication struct {
	username string
	password string
}

func (au authentication) getBasicAuth() string {
	return fmt.Sprintf(
		"Authorization : Basic %s:%s",
		au.username,
		au.password,
	)
}
