package password

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	"golang.org/x/crypto/argon2"
)

const (
	memory      = 19 * 1024
	iterations  = 2
	parallelism = 1
	saltLength  = 16
	keyLength   = 32
	minLength   = 12
	maxLength   = 128
)

func Validate(value string) error {
	length := utf8.RuneCountInString(value)
	if length < minLength || length > maxLength {
		return fmt.Errorf("password must be between %d and %d characters", minLength, maxLength)
	}
	return nil
}

func Hash(value string) (string, error) {
	if err := Validate(value); err != nil {
		return "", err
	}
	salt := make([]byte, saltLength)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("generate password salt: %w", err)
	}
	hash := argon2.IDKey([]byte(value), salt, iterations, memory, parallelism, keyLength)
	return fmt.Sprintf("$argon2id$v=19$m=%d,t=%d,p=%d$%s$%s",
		memory, iterations, parallelism,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(hash)), nil
}

func Verify(encoded, value string) bool {
	params, salt, expected, ok := parse(encoded)
	if !ok {
		dummy := argon2.IDKey([]byte(value), []byte("hidropedia-dummy-salt"), iterations, memory, parallelism, keyLength)
		subtle.ConstantTimeCompare(dummy, make([]byte, keyLength))
		return false
	}
	actual := argon2.IDKey([]byte(value), salt, params.iterations, params.memory, params.parallelism, uint32(len(expected)))
	return subtle.ConstantTimeCompare(actual, expected) == 1
}

type parameters struct {
	memory      uint32
	iterations  uint32
	parallelism uint8
}

func parse(encoded string) (parameters, []byte, []byte, bool) {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[1] != "argon2id" || parts[2] != "v=19" {
		return parameters{}, nil, nil, false
	}
	var params parameters
	for _, item := range strings.Split(parts[3], ",") {
		pair := strings.SplitN(item, "=", 2)
		if len(pair) != 2 {
			return parameters{}, nil, nil, false
		}
		value, err := strconv.ParseUint(pair[1], 10, 32)
		if err != nil {
			return parameters{}, nil, nil, false
		}
		switch pair[0] {
		case "m":
			params.memory = uint32(value)
		case "t":
			params.iterations = uint32(value)
		case "p":
			if value > 255 {
				return parameters{}, nil, nil, false
			}
			params.parallelism = uint8(value)
		default:
			return parameters{}, nil, nil, false
		}
	}
	if params.memory < 8*1024 || params.memory > 128*1024 || params.iterations < 1 || params.iterations > 5 || params.parallelism < 1 || params.parallelism > 4 {
		return parameters{}, nil, nil, false
	}
	salt, saltErr := base64.RawStdEncoding.DecodeString(parts[4])
	hash, hashErr := base64.RawStdEncoding.DecodeString(parts[5])
	if saltErr != nil || hashErr != nil || len(salt) < saltLength || len(salt) > 64 || len(hash) < 16 || len(hash) > 64 {
		return parameters{}, nil, nil, false
	}
	return params, salt, hash, true
}
