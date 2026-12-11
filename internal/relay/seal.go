// Sealer encrypts what the relay must store (webhook secrets, owner data) with AES-256-GCM under numbered keys.
package relay

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"regexp"
	"strings"
)

// Sealer holds the ciphers of a key list; the keys live only in process memory, never in state or logs.
type Sealer struct {
	current string                 // number of the key that seals; "" is a bare key
	aeads   map[string]cipher.AEAD // every key that opens, by number
}

// A bare key seals as sealed:v1:<data>, the form written before keys had numbers; a numbered key names itself and its
// algorithm in sealed:v2:a256gcm:<number>:<data>.
const (
	sealPrefix   = "sealed:v1:"
	sealPrefixV2 = "sealed:v2:a256gcm:"
)

var sealKeyNumber = regexp.MustCompile(`^[1-9][0-9]{0,8}$`)

var errSealedUnreadable = fault("sealed_unreadable")

// NewSealer reads a comma-separated list of base64 32-byte keys, each bare or written <number>:<key>. The first seals
// and all of them open, so a key is replaced by putting the new one in front and dropping the old one after Reseal.
// An empty list returns nil so the features that need it stay off.
func NewSealer(keys string) (*Sealer, error) {
	if keys == "" {
		return nil, nil
	}
	s := &Sealer{aeads: map[string]cipher.AEAD{}}
	for i, entry := range strings.Split(keys, ",") {
		number, key, numbered := strings.Cut(entry, ":")
		if !numbered {
			number, key = "", entry
		}
		raw, err := base64.StdEncoding.DecodeString(key)
		if err != nil || len(raw) != 32 || numbered && !sealKeyNumber.MatchString(number) || s.aeads[number] != nil {
			return nil, errors.New("must be base64 of 32 bytes, or a list of them with distinct numbers (<number>:<key>,...)")
		}
		block, err := aes.NewCipher(raw)
		if err != nil {
			return nil, err
		}
		if s.aeads[number], err = cipher.NewGCM(block); err != nil {
			return nil, err
		}
		if i == 0 {
			s.current = number
		}
	}
	return s, nil
}

// Numbered reports that new values name their key; owner data requires it, so its master key can always be replaced.
func (s *Sealer) Numbered() bool { return s.current != "" }

// SharesKey reports that some key is in both lists, whatever numbers or encoding they give it.
func (s *Sealer) SharesKey(other *Sealer) bool {
	if s == nil || other == nil {
		return false
	}
	for _, a := range s.aeads {
		nonce := make([]byte, a.NonceSize()) // the probe never leaves this function, so a fixed nonce gives nothing away
		probe := a.Seal(nil, nonce, nil, nil)
		for _, b := range other.aeads {
			if _, err := b.Open(nil, nonce, probe, nil); err == nil {
				return true
			}
		}
	}
	return false
}

func (s *Sealer) prefix() string {
	if !s.Numbered() {
		return sealPrefix
	}
	return sealPrefixV2 + s.current + ":"
}

// Seal binds the ciphertext to aad (the owning record's ID), so a value copied to another record does not open.
func (s *Sealer) Seal(plain, aad string) string {
	aead := s.aeads[s.current]
	nonce := make([]byte, aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		panic(err)
	}
	return s.prefix() + base64.RawStdEncoding.EncodeToString(aead.Seal(nonce, nonce, []byte(plain), []byte(aad)))
}

// Open fails without a key, on another record's aad, on tampering and on a value sealed under a key not in the list.
func (s *Sealer) Open(sealed, aad string) (string, error) {
	if s == nil {
		return "", errSealedUnreadable
	}
	if data, ok := strings.CutPrefix(sealed, sealPrefix); ok {
		for _, aead := range s.aeads { // v1 does not say which key sealed it
			if plain, err := unseal(aead, data, aad); err == nil {
				return plain, nil
			}
		}
	} else if rest, ok := strings.CutPrefix(sealed, sealPrefixV2); ok {
		number, data, _ := strings.Cut(rest, ":")
		if aead := s.aeads[number]; aead != nil && number != "" {
			return unseal(aead, data, aad)
		}
	}
	return "", errSealedUnreadable
}

func unseal(aead cipher.AEAD, data, aad string) (string, error) {
	b, err := base64.RawStdEncoding.DecodeString(data)
	n := aead.NonceSize()
	if err != nil || len(b) < n {
		return "", errSealedUnreadable
	}
	plain, err := aead.Open(nil, b[:n], b[n:], []byte(aad))
	if err != nil {
		return "", errSealedUnreadable
	}
	return string(plain), nil
}

// Reseal moves a value sealed under an older key to the current one; changed is false when it is already there.
func (s *Sealer) Reseal(sealed, aad string) (out string, changed bool, err error) {
	if strings.HasPrefix(sealed, s.prefix()) {
		return sealed, false, nil
	}
	plain, err := s.Open(sealed, aad)
	if err != nil {
		return sealed, false, err
	}
	return s.Seal(plain, aad), true, nil
}
