// Package bundlesig verifies signed release manifests without reopening verified files.
package bundlesig

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/YuanZhe-99/MyGo-Helper/fsutil"
	"github.com/cloudflare/circl/sign/mldsa/mldsa65"
	"os"
	"slices"
	"sort"
	"strings"
)

const maxManifestSize = 1 << 20

// Verifier binds an application's release keys, allowed names and byte limit.
// Notes: a configured PQ key always requires a second valid signature.
type Verifier struct {
	Key          ed25519.PublicKey
	PQ           *mldsa65.PublicKey
	AllowedFiles []string
	MaxFile      int64
}

// Manifest lists the bundle's files and their SHA-256.
type Manifest struct {
	Version string            `json:"version"`
	Files   map[string]string `json:"files"`
}

// Sign writes bundle.json, bundle.sig (Ed25519), and when pqKey is
// non-nil also bundle.pqsig (deterministic ML-DSA-65, FIPS 204).
// Side effects: writes the manifest and signature files into dir.
func Sign(dir, version string, allowed []string, key ed25519.PrivateKey, pqKey *mldsa65.PrivateKey) error {
	if len(key) != ed25519.PrivateKeySize || strings.TrimSpace(version) == "" {
		return errors.New("invalid signing key or empty version")
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	m := Manifest{Version: version, Files: map[string]string{}}
	for _, f := range allowed {
		if !fsutil.SafePathComponent(f) {
			return errors.New("invalid signing filename")
		}
		data, err := fsutil.ReadRegularFileInRoot(root, f, 256<<20)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		sum := sha256.Sum256(data)
		m.Files[f] = hex.EncodeToString(sum[:])
	}
	if len(m.Files) == 0 {
		return fmt.Errorf("nothing to sign in %s", dir)
	}
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	if err := fsutil.WriteFileAtomicInRoot(root, "bundle.json", data, 0o644); err != nil {
		return err
	}
	sig := base64.StdEncoding.EncodeToString(ed25519.Sign(key, data))
	if err := fsutil.WriteFileAtomicInRoot(root, "bundle.sig", []byte(sig+"\n"), 0o644); err != nil {
		return err
	}
	if pqKey != nil {
		var pqSig [mldsa65.SignatureSize]byte
		if err := mldsa65.SignTo(pqKey, data, nil, false, pqSig[:]); err != nil {
			return err
		}
		enc := base64.StdEncoding.EncodeToString(pqSig[:])
		if err := fsutil.WriteFileAtomicInRoot(root, "bundle.pqsig", []byte(enc+"\n"), 0o644); err != nil {
			return err
		}
	}
	return nil
}

// Bundle is a verified bundle: its manifest and the contents of every file
// it lists, exactly the bytes that were hashed during verification.
type Bundle struct {
	Manifest
	// Data maps each manifest file name to its verified contents.
	Data map[string][]byte
}

// Names returns the bundle's file names, sorted.
func (b Bundle) Names() []string {
	names := make([]string, 0, len(b.Data))
	for n := range b.Data {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// Read loads dir's bundle, checks the manifest signature with key and every
// listed file's hash, and returns the verified contents.
//
// Inputs: dir, a possibly user-writable app directory; key, the release key.
// Returns: the bundle when everything matches.
// Notes: opens dir via os.OpenRoot and reads each file once via
// ReadRegularFileInRoot (refusing symlinks, junctions, FIFOs, and oversized
// files). Callers install Bundle.Data and never read dir again, closing TOCTOU.
func (v Verifier) Read(dir string) (Bundle, error) {
	var b Bundle
	root, err := os.OpenRoot(dir)
	if err != nil {
		return b, fmt.Errorf("open bundle directory: %w", err)
	}
	defer root.Close()
	return v.readRoot(root)
}

// readRoot verifies files relative to the same directory handle used for the install policy check.
func (v Verifier) readRoot(root *os.Root) (Bundle, error) {
	var b Bundle
	key, pqKey := v.Key, v.PQ
	data, err := fsutil.ReadRegularFileInRoot(root, "bundle.json", maxManifestSize)
	if err != nil {
		return b, fmt.Errorf("unsigned bundle: %w", err)
	}
	sigText, err := fsutil.ReadRegularFileInRoot(root, "bundle.sig", maxManifestSize)
	if err != nil {
		return b, fmt.Errorf("unsigned bundle: %w", err)
	}
	sig, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(sigText)))
	if err != nil || len(sig) != ed25519.SignatureSize || len(key) != ed25519.PublicKeySize || !ed25519.Verify(key, data, sig) {
		return b, errors.New("bundle signature does not verify")
	}
	if pqKey != nil {
		pqSigText, err := fsutil.ReadRegularFileInRoot(root, "bundle.pqsig", maxManifestSize)
		if err != nil {
			return b, fmt.Errorf("missing post-quantum bundle signature: %w", err)
		}
		pqSig, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(pqSigText)))
		if err != nil || len(pqSig) != mldsa65.SignatureSize || !mldsa65.Verify(pqKey, data, nil, pqSig) {
			return b, errors.New("post-quantum bundle signature does not verify")
		}
	}

	limit := v.MaxFile
	if limit <= 0 {
		limit = 256 << 20
	}
	var m Manifest
	if err := json.Unmarshal(data, &m); err != nil {
		return b, err
	}
	if len(m.Files) == 0 {
		return b, errors.New("bundle manifest lists no files")
	}
	b.Manifest = m
	names := make([]string, 0, len(m.Files))
	for n := range m.Files {
		names = append(names, n)
	}
	sort.Strings(names)
	files := make(map[string][]byte, len(names))
	for _, n := range names {
		if !fsutil.SafePathComponent(n) || !slices.Contains(v.AllowedFiles, n) {
			return b, fmt.Errorf("disallowed file name %q in manifest", n)
		}
		content, err := fsutil.ReadRegularFileInRoot(root, n, limit)
		if err != nil {
			return b, err
		}
		sum := sha256.Sum256(content)
		if hex.EncodeToString(sum[:]) != m.Files[n] {
			return b, fmt.Errorf("%s does not match the signed manifest", n)
		}
		files[n] = content
	}
	b.Data = files
	return b, nil
}
