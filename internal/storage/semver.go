package storage

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

type semVer struct {
	major int
	minor int
	patch int
}

func (s semVer) String() string {
	return fmt.Sprintf("v%d.%d.%d", s.major, s.minor, s.patch)
}

func (s semVer) MarshalJSON() ([]byte, error) {
	return json.Marshal(s.String())
}

func (s *semVer) UnmarshalJSON(data []byte) error {
	stripped := strings.Trim(string(data), `"`)
	ver, err := toSemVer(stripped)
	if err != nil {
		return err
	}
	s = &ver
	return nil
}

func toSemVer(v string) (semVer, error) {
	v = strings.TrimPrefix(v, "v")

	comp := strings.Split(v, ".")
	if len(comp) != 3 {
		return semVer{}, errors.New("invalid version")
	}

	major, err := strconv.Atoi(comp[0])
	if err != nil {
		return semVer{}, errors.New("invalid major")
	}

	minor, err := strconv.Atoi(comp[1])
	if err != nil {
		return semVer{}, errors.New("invalid minor")
	}

	patch, err := strconv.Atoi(comp[2])
	if err != nil {
		return semVer{}, errors.New("invalid patch")
	}

	return semVer{major: major, minor: minor, patch: patch}, nil
}
