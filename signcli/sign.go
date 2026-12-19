// Package signcli provides the shared signing commands for host-owned release tooling.
package signcli

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/YuanZhe-99/MyGo-Helper/bundlesig"
	"github.com/cloudflare/circl/sign/mldsa/mldsa65"
)

// Config keeps environment variable names and signed files local to each application.
type Config struct {
	KeyEnv, PQEnv string
	Files         []string
	RequirePQ     bool
}

// Run parses the historical command spellings without changing global flags.
// Inputs: args starts with the command name. Secrets enter only through the configured environment.
func (o Config) Run(args []string) error {
	if len(args) < 1 {
		return errors.New("expected keygen, sign or bundle")
	}
	fs := flag.NewFlagSet(args[0], flag.ContinueOnError)
	switch args[0] {
	case "keygen":
		out := fs.String("out", "", "new Ed25519 private key file")
		pq := fs.String("pq-out", "", "optional new ML-DSA-65 seed file")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		if fs.NArg() != 0 {
			return errors.New("unexpected positional arguments")
		}
		return Keygen(*out, *pq)
	case "sign", "bundle":
		dir := fs.String("dir", "", "bundle directory")
		v := fs.String("version", "", "release version")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		if fs.NArg() != 0 {
			return errors.New("unexpected positional arguments")
		}
		return o.Sign(*dir, *v)
	default:
		return errors.New("unknown signing command")
	}
}

// Sign reads the host-specific key material and signs only allowlisted files.
func (o Config) Sign(dir, version string) error {
	if dir == "" || version == "" {
		return errors.New("-dir and -version are required")
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(os.Getenv(o.KeyEnv)))
	defer clear(raw)
	if err != nil || len(raw) != ed25519.PrivateKeySize {
		return errors.New("invalid signing key")
	}
	var pqKey *mldsa65.PrivateKey
	if env := strings.TrimSpace(os.Getenv(o.PQEnv)); env != "" {
		pqRaw, err := base64.StdEncoding.DecodeString(env)
		defer clear(pqRaw)
		if err != nil {
			return errors.New("the configured secondary key is not base64")
		}
		switch len(pqRaw) {
		case mldsa65.SeedSize:
			var seed [mldsa65.SeedSize]byte
			defer clear(seed[:])
			copy(seed[:], pqRaw)
			_, pqKey = mldsa65.NewKeyFromSeed(&seed)
		case mldsa65.PrivateKeySize:
			var sk mldsa65.PrivateKey
			if err := sk.UnmarshalBinary(pqRaw); err != nil {
				return errors.New("the configured secondary key is malformed")
			}
			pqKey = &sk
		default:
			return errors.New("the configured secondary key has the wrong length")
		}
	}
	if o.RequirePQ && pqKey == nil {
		return errors.New("this build requires a secondary signing key")
	}
	return bundlesig.Sign(dir, version, o.Files, ed25519.PrivateKey(raw), pqKey)
}

// Keygen writes a new Ed25519 private key to out (and optionally an ML-DSA-65
// seed to pqOut) and prints the public key(s).
// Side effects: creates out/pqOut with mode 0600; refuses to replace files.
func Keygen(out, pqOut string) error {
	if out == "" {
		return fmt.Errorf("-out is required")
	}
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return err
	}
	defer clear(priv)
	var pqPublic string
	files := []string{out}
	contents := [][]byte{priv}
	if pqOut != "" {
		var seed [mldsa65.SeedSize]byte
		defer clear(seed[:])
		if _, err := rand.Read(seed[:]); err != nil {
			return err
		}
		pqPub, _ := mldsa65.NewKeyFromSeed(&seed)
		pqBytes, err := pqPub.MarshalBinary()
		if err != nil {
			return err
		}
		files = append(files, pqOut)
		contents = append(contents, seed[:])
		pqPublic = base64.StdEncoding.EncodeToString(pqBytes)
	}
	if err := writeExclusive(files, contents); err != nil {
		return err
	}
	fmt.Println(base64.StdEncoding.EncodeToString(pub))
	if pqPublic != "" {
		fmt.Println("pq:", pqPublic)
	}
	return nil
}

// writeExclusive reserves all output paths before writing and removes only files created by this invocation on failure.
func writeExclusive(paths []string, contents [][]byte) (err error) {
	var files []*os.File
	var created []os.FileInfo
	defer func() {
		for _, f := range files {
			err = errors.Join(err, f.Close())
		}
		if err != nil {
			for i, info := range created {
				if current, e := os.Lstat(paths[i]); e == nil && os.SameFile(current, info) {
					err = errors.Join(err, os.Remove(paths[i]))
				}
			}
		}
	}()
	for _, path := range paths {
		f, e := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if e != nil {
			return e
		}
		files = append(files, f)
		info, e := f.Stat()
		if e != nil {
			return e
		}
		created = append(created, info)
	}
	for i, f := range files {
		data := append(base64.StdEncoding.AppendEncode(nil, contents[i]), '\n')
		_, e := f.Write(data)
		clear(data)
		if e != nil {
			return e
		}
		if e := f.Sync(); e != nil {
			return e
		}
	}
	return nil
}
