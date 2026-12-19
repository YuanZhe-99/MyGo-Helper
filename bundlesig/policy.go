package bundlesig

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/cloudflare/circl/sign/mldsa/mldsa65"
)

// ErrNoKey identifies an intentionally unconfigured development build.
var ErrNoKey = errors.New("this build has no release key")

// ParsePublicKey distinguishes an absent primary key from an invalid configuration.
func ParsePublicKey(text string) (ed25519.PublicKey, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil, ErrNoKey
	}
	b, err := base64.StdEncoding.DecodeString(text)
	if err != nil || len(b) != ed25519.PublicKeySize {
		return nil, errors.New("malformed release.pub")
	}
	return ed25519.PublicKey(b), nil
}

// ParsePQ decodes the optional application public key. Only an empty value disables it.
func ParsePQ(text string) (*mldsa65.PublicKey, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil, nil
	}
	data, err := base64.StdEncoding.DecodeString(text)
	var key mldsa65.PublicKey
	if err != nil || len(data) != mldsa65.PublicKeySize || key.UnmarshalBinary(data) != nil {
		return nil, errors.New("malformed release.pqpub")
	}
	return &key, nil
}

// ReadInstall enforces a host's build policy before allowing a development install.
// Returns: verified contents and signed=true, or an explicit development fallback.
// Notes: any signature marker, read error or enforced policy disables unsigned fallback.
func (v Verifier) ReadInstall(dir string, allowUnsigned, requireSigned bool, keyErr error) (Bundle, bool, error) {
	if keyErr != nil && keyErr != ErrNoKey {
		return Bundle{}, false, keyErr
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return Bundle{}, false, err
	}
	defer root.Close()
	signed := requireSigned || v.PQ != nil
	for _, name := range []string{"bundle.json", "bundle.sig", "bundle.pqsig"} {
		if _, err := root.Lstat(name); err == nil {
			signed = true
		} else if !errors.Is(err, os.ErrNotExist) {
			return Bundle{}, false, err
		}
	}
	if !signed && allowUnsigned {
		return Bundle{}, false, nil
	}
	if !signed {
		return Bundle{}, false, errors.New("unsigned install requires explicit development permission")
	}
	if keyErr != nil {
		return Bundle{}, false, keyErr
	}
	b, err := v.readRoot(root)
	if err != nil {
		return Bundle{}, false, fmt.Errorf("verify install bundle: %w", err)
	}
	return b, true, nil
}

// packageMessage binds a file digest to the host's established package domain.
func packageMessage(domain string, data []byte) []byte {
	hash := sha256.Sum256(data)
	return append([]byte(domain), hash[:]...)
}

// SignPackage signs a standalone download using the application's domain and key.
func SignPackage(domain string, data []byte, key ed25519.PrivateKey) ([]byte, error) {
	if domain == "" || len(key) != ed25519.PrivateKeySize {
		return nil, errors.New("missing package domain or invalid signing key")
	}
	sig := ed25519.Sign(key, packageMessage(domain, data))
	return []byte(base64.StdEncoding.EncodeToString(sig) + "\n"), nil
}

// VerifyPackage checks the package signature in the caller's domain without accepting a manifest signature.
func VerifyPackage(domain string, data, sig []byte, key ed25519.PublicKey) error {
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(sig)))
	if domain == "" || err != nil || len(raw) != ed25519.SignatureSize || len(key) != ed25519.PublicKeySize {
		return errors.New("the package signature is malformed")
	}
	if !ed25519.Verify(key, packageMessage(domain, data), raw) {
		return errors.New("package signature does not verify")
	}
	return nil
}
