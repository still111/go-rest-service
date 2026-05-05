package handler

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/google/uuid"
)

func optionalQueryUUID(q url.Values, key string) (*uuid.UUID, error) {
	s := strings.TrimSpace(q.Get(key))
	if s == "" {
		return nil, nil
	}
	id, err := uuid.Parse(s)
	if err != nil {
		return nil, fmt.Errorf("%s must be a UUID", key)
	}
	return &id, nil
}
